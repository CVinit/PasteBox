package httpserver

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/config"
	"pastebox/internal/redisstore"
)

type pipeRedisBroker struct {
	mu       sync.Mutex
	down     bool
	counters map[string]int64
	subs     map[string][]chan string
}

func newPipeRedisBroker() *pipeRedisBroker {
	return &pipeRedisBroker{
		counters: map[string]int64{},
		subs:     map[string][]chan string{},
	}
}

func (b *pipeRedisBroker) setDown(down bool) {
	b.mu.Lock()
	b.down = down
	b.mu.Unlock()
}

func (b *pipeRedisBroker) dial(ctx context.Context, _ string, _ string) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	down := b.down
	b.mu.Unlock()
	if down {
		return nil, errors.New("simulated redis outage")
	}
	cConn, sConn := net.Pipe()
	go b.serve(sConn)
	return cConn, nil
}

func (b *pipeRedisBroker) serve(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	bw := bufio.NewWriter(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil || len(line) < 2 || line[0] != '*' {
			return
		}
		argCount, err := strconv.Atoi(strings.TrimSpace(line[1:]))
		if err != nil || argCount <= 0 {
			return
		}
		args := make([]string, argCount)
		for i := 0; i < argCount; i++ {
			lenLine, err := br.ReadString('\n')
			if err != nil || len(lenLine) < 2 || lenLine[0] != '$' {
				return
			}
			n, err := strconv.Atoi(strings.TrimSpace(lenLine[1:]))
			if err != nil || n < 0 {
				return
			}
			buf := make([]byte, n+2)
			if _, err := readFull(br, buf); err != nil {
				return
			}
			args[i] = string(buf[:n])
		}

		b.mu.Lock()
		if b.down {
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()

		switch strings.ToUpper(args[0]) {
		case "PING":
			_, _ = bw.WriteString("+PONG\r\n")
		case "INCR":
			b.mu.Lock()
			b.counters[args[1]]++
			val := b.counters[args[1]]
			b.mu.Unlock()
			_, _ = bw.WriteString(fmt.Sprintf(":%d\r\n", val))
		case "DECR":
			b.mu.Lock()
			b.counters[args[1]]--
			val := b.counters[args[1]]
			b.mu.Unlock()
			_, _ = bw.WriteString(fmt.Sprintf(":%d\r\n", val))
		case "PEXPIRE":
			_, _ = bw.WriteString(":1\r\n")
		case "PUBLISH":
			chName, msg := args[1], args[2]
			b.mu.Lock()
			listeners := append([]chan string(nil), b.subs[chName]...)
			b.mu.Unlock()
			for _, ch := range listeners {
				select {
				case ch <- msg:
				default:
				}
			}
			_, _ = bw.WriteString(fmt.Sprintf(":%d\r\n", len(listeners)))
		case "SUBSCRIBE":
			chName := args[1]
			msgCh := make(chan string, 16)
			b.mu.Lock()
			b.subs[chName] = append(b.subs[chName], msgCh)
			b.mu.Unlock()
			_, _ = bw.WriteString(fmt.Sprintf("*3\r\n$9\r\nsubscribe\r\n$%d\r\n%s\r\n:1\r\n", len(chName), chName))
			_ = bw.Flush()
			for msg := range msgCh {
				if _, err := bw.WriteString(fmt.Sprintf("*3\r\n$7\r\nmessage\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(chName), chName, len(msg), msg)); err != nil {
					return
				}
				if err := bw.Flush(); err != nil {
					return
				}
			}
			return
		default:
			_, _ = bw.WriteString("-ERR unsupported\r\n")
		}
		if err := bw.Flush(); err != nil {
			return
		}
	}
}

func readFull(r *bufio.Reader, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := r.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func TestReadinessCacheDistributedRateLimitAndCrossInstanceSSEWakeup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Readiness short cache deduplicates probe bursts
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	cfg.MetricsToken = "test-metrics-token-1234567890123456"
	cfg.RateLimit = config.RateLimitConfig{
		Enabled:       true,
		WindowSeconds: 60,
		AuthLimit:     100,
		WriteLimit:    2,
		UploadLimit:   100,
		DownloadLimit: 100,
		WebhookLimit:  100,
	}

	var readinessProbes atomic.Int32
	sharedSvc := app.New(cfg)
	logger := slog.New(slog.NewTextHandler(testWriter{t: t}, nil))

	serverA := NewWithServiceAndReadiness(cfg, logger, sharedSvc, func(context.Context) []ReadinessComponent {
		readinessProbes.Add(1)
		return []ReadinessComponent{{Name: "redis", Status: "ok"}}
	})
	defer serverA.ShutdownStatusStreams()

	serverB := NewWithServiceAndReadiness(cfg, logger, sharedSvc, nil)
	serverB.statusSyncInterval = time.Hour // Disable ticker polling so only Pub/Sub wakeup can trigger SSE push!
	defer serverB.ShutdownStatusStreams()

	for i := 0; i < 5; i++ {
		rec := httptest.NewRecorder()
		serverA.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		assertStatus(t, rec, http.StatusOK)
	}
	if got := readinessProbes.Load(); got != 1 {
		t.Fatalf("expected /readyz burst to cache downstream checks (probes=1), got %d", got)
	}

	// 2. Distributed rate limit across serverA and serverB via Redis + graceful fallback on outage
	broker := newPipeRedisBroker()
	redisA := redisstore.New(redisstore.Options{Addr: "pipe:6379", DialContext: broker.dial})
	defer redisA.Close()
	redisB := redisstore.New(redisstore.Options{Addr: "pipe:6379", DialContext: broker.dial})
	defer redisB.Close()

	serverA.AttachRedis(ctx, redisA)
	serverB.AttachRedis(ctx, redisB)

	clientA := newHTTPTestClient(t, serverA)
	user := registerHTTPUser(t, clientA, "redis-user@example.com", "Redis User")

	// Copy session cookie to clientB (simulating load balancer routing same user across 2 API pods)
	clientB := newHTTPTestClient(t, serverB)
	for k, c := range clientA.cookies {
		copied := *c
		clientB.cookies[k] = &copied
	}
	csrfRes := clientB.do(httptest.NewRequest(http.MethodGet, "/api/v1/csrf", nil))
	assertStatus(t, csrfRes, http.StatusOK)

	res1 := clientA.json(http.MethodPost, "/api/v1/pastes", `{"title":"P1","text":"1","expiresInSeconds":3600}`)
	assertStatus(t, res1, http.StatusCreated)
	res2 := clientB.json(http.MethodPost, "/api/v1/pastes", `{"title":"P2","text":"2","expiresInSeconds":3600}`)
	assertStatus(t, res2, http.StatusCreated)
	res3 := clientA.json(http.MethodPost, "/api/v1/pastes", `{"title":"P3","text":"3","expiresInSeconds":3600}`)
	assertRateLimited(t, res3)

	// Simulate Redis outage: serverB falls back to local in-memory limiter (which still has fresh budget=2) rather than 500
	broker.setDown(true)
	resFallback := clientB.json(http.MethodPost, "/api/v1/pastes", `{"title":"Fallback","text":"ok","expiresInSeconds":3600}`)
	assertStatus(t, resFallback, http.StatusCreated)
	broker.setDown(false)

	// 3. Cross-instance SSE wakeup via Redis Pub/Sub (without waiting for 1h ticker!)
	statusStore := &mutableAccountStatusStore{}
	svcSub, err := app.NewWithStorage(ctx, cfg, app.Stores{
		Content: app.ContentStores{AccountStatus: statusStore},
	})
	if err != nil {
		t.Fatalf("new service with status store: %v", err)
	}
	_ = user
	subOnlyServer := NewWithServiceAndReadiness(cfg, logger, svcSub, nil)
	subOnlyServer.statusSyncInterval = time.Hour
	defer subOnlyServer.ShutdownStatusStreams()
	subOnlyServer.AttachRedis(ctx, redisB)
	time.Sleep(40 * time.Millisecond)

	subClient := newHTTPTestClient(t, subOnlyServer)
	regRes := registerHTTPUser(t, subClient, "sse-pubsub@example.com", "SSE User")
	var regPayload struct {
		User app.UserView `json:"user"`
	}
	decodeResponse(t, regRes, &regPayload)

	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()
	streamReq := httptest.NewRequest(http.MethodGet, "/api/v1/me/events", nil).WithContext(streamCtx)
	for _, c := range subClient.cookies {
		streamReq.AddCookie(c)
	}

	flushedEvents := make(chan string, 8)
	streamWriter := newChannelSSEWriter(flushedEvents)
	go subOnlyServer.ServeHTTP(streamWriter, streamReq)

	// Drain initial snapshot
	select {
	case first := <-flushedEvents:
		if !strings.Contains(first, "event: status") {
			t.Fatalf("expected initial status event, got %q", first)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for initial SSE snapshot")
	}

	// Mutate backing store directly (zero in-process notifier fired on svcSub!), then publish from remote redisA!
	statusStore.setPaste("pst_remote_pubsub", "active", time.Now().UTC())
	if err := redisA.Publish(ctx, redisstore.StatusChannel, "user:"+regPayload.User.ID); err != nil {
		t.Fatalf("redisA Publish: %v", err)
	}

	select {
	case pushed := <-flushedEvents:
		if !strings.Contains(pushed, "pst_remote_pubsub") {
			t.Fatalf("expected pushed status snapshot with remote paste id, got %q", pushed)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for immediate cross-instance Redis Pub/Sub SSE wakeup")
	}
}

type mutableAccountStatusStore struct {
	mu     sync.Mutex
	pastes []app.PasteStatus
}

func (s *mutableAccountStatusStore) setPaste(id string, status string, updatedAt time.Time) {
	s.mu.Lock()
	s.pastes = []app.PasteStatus{{ID: id, Status: status, UpdatedAt: updatedAt}}
	s.mu.Unlock()
}

func (s *mutableAccountStatusStore) AccountStatus(_ context.Context, _ string, _ ...app.AccountStatusOptions) (app.AccountStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return app.AccountStatus{
		Transfers: []app.TransferStatus{},
		Pastes:    append([]app.PasteStatus(nil), s.pastes...),
	}, nil
}

type channelSSEWriter struct {
	mu     sync.Mutex
	header http.Header
	code   int
	buf    strings.Builder
	events chan string
}

func newChannelSSEWriter(events chan string) *channelSSEWriter {
	return &channelSSEWriter{
		header: http.Header{},
		events: events,
	}
}

func (w *channelSSEWriter) Header() http.Header {
	return w.header
}

func (w *channelSSEWriter) WriteHeader(statusCode int) {
	w.mu.Lock()
	w.code = statusCode
	w.mu.Unlock()
}

func (w *channelSSEWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}

func (w *channelSSEWriter) Flush() {
	w.mu.Lock()
	chunk := w.buf.String()
	w.buf.Reset()
	w.mu.Unlock()
	if chunk != "" {
		select {
		case w.events <- chunk:
		default:
		}
	}
}
