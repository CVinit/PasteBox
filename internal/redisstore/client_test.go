package redisstore

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeRESPServer struct {
	password string
	mu       sync.Mutex
	strings  map[string]string
	counters map[string]int64
	subs     map[string][]chan string
}

func newFakeRESPServer(password string) *fakeRESPServer {
	return &fakeRESPServer{
		password: password,
		strings:  map[string]string{},
		counters: map[string]int64{},
		subs:     map[string][]chan string{},
	}
}

func (s *fakeRESPServer) dialContext(ctx context.Context, _ string, _ string) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clientConn, serverConn := net.Pipe()
	go s.serveConn(serverConn)
	return clientConn, nil
}

func (s *fakeRESPServer) serveConn(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	bw := bufio.NewWriter(conn)
	authed := s.password == ""

	for {
		val, err := readReply(br)
		if err != nil {
			return
		}
		if val.kind != '*' || len(val.array) == 0 {
			return
		}
		args := make([]string, len(val.array))
		for i, item := range val.array {
			args[i] = item.stringValue()
		}
		cmd := strings.ToUpper(args[0])
		if cmd == "AUTH" {
			if len(args) >= 2 && args[1] == s.password {
				authed = true
				_, _ = bw.WriteString("+OK\r\n")
			} else {
				_, _ = bw.WriteString("-ERR invalid password\r\n")
			}
			_ = bw.Flush()
			continue
		}
		if !authed {
			_, _ = bw.WriteString("-NOAUTH Authentication required\r\n")
			_ = bw.Flush()
			continue
		}

		switch cmd {
		case "PING":
			_, _ = bw.WriteString("+PONG\r\n")
		case "GET":
			s.mu.Lock()
			v, ok := s.strings[args[1]]
			s.mu.Unlock()
			if !ok {
				_, _ = bw.WriteString("$-1\r\n")
			} else {
				_, _ = bw.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))
			}
		case "SET":
			s.mu.Lock()
			s.strings[args[1]] = args[2]
			s.mu.Unlock()
			_, _ = bw.WriteString("+OK\r\n")
		case "INCR":
			s.mu.Lock()
			s.counters[args[1]]++
			n := s.counters[args[1]]
			s.mu.Unlock()
			_, _ = bw.WriteString(fmt.Sprintf(":%d\r\n", n))
		case "DECR":
			s.mu.Lock()
			s.counters[args[1]]--
			n := s.counters[args[1]]
			s.mu.Unlock()
			_, _ = bw.WriteString(fmt.Sprintf(":%d\r\n", n))
		case "PEXPIRE":
			_, _ = bw.WriteString(":1\r\n")
		case "PUBLISH":
			chName, payload := args[1], args[2]
			s.mu.Lock()
			listeners := append([]chan string(nil), s.subs[chName]...)
			s.mu.Unlock()
			for _, ch := range listeners {
				select {
				case ch <- payload:
				default:
				}
			}
			_, _ = bw.WriteString(":" + strconv.Itoa(len(listeners)) + "\r\n")
		case "SUBSCRIBE":
			chName := args[1]
			msgCh := make(chan string, 16)
			s.mu.Lock()
			s.subs[chName] = append(s.subs[chName], msgCh)
			s.mu.Unlock()
			_, _ = bw.WriteString(fmt.Sprintf("*3\r\n$9\r\nsubscribe\r\n$%d\r\n%s\r\n:1\r\n", len(chName), chName))
			_ = bw.Flush()
			for payload := range msgCh {
				if _, err := bw.WriteString(fmt.Sprintf("*3\r\n$7\r\nmessage\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(chName), chName, len(payload), payload)); err != nil {
					return
				}
				if err := bw.Flush(); err != nil {
					return
				}
			}
			return
		default:
			_, _ = bw.WriteString("-ERR unknown command\r\n")
		}
		if err := bw.Flush(); err != nil {
			return
		}
	}
}

func TestRedisClientAuthPingCacheRateLimitAndPubSub(t *testing.T) {
	srv := newFakeRESPServer("s3cr3t")
	clientA := New(Options{
		Addr:        "pipe-redis:6379",
		Password:    "s3cr3t",
		DialContext: srv.dialContext,
	})
	defer clientA.Close()

	clientB := New(Options{
		Addr:        "pipe-redis:6379",
		Password:    "s3cr3t",
		DialContext: srv.dialContext,
	})
	defer clientB.Close()

	badClient := New(Options{
		Addr:        "pipe-redis:6379",
		Password:    "wrong",
		DialContext: srv.dialContext,
	})
	defer badClient.Close()

	ctx := context.Background()
	if err := badClient.Ping(ctx); err == nil {
		t.Fatal("expected AUTH failure with wrong password")
	}
	if err := clientA.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}

	if err := clientA.SetPX(ctx, "ready:test", "ok", 5*time.Second); err != nil {
		t.Fatalf("SetPX: %v", err)
	}
	if val, ok, err := clientB.Get(ctx, "ready:test"); err != nil || !ok || val != "ok" {
		t.Fatalf("Get across clientB: val=%q ok=%v err=%v", val, ok, err)
	}

	// Cross-instance distributed rate limiting + shared NAT IP rollback protection
	now := time.Date(2026, 12, 6, 12, 0, 10, 0, time.UTC)
	for i := 0; i < 2; i++ {
		c := clientA
		if i == 1 {
			c = clientB
		}
		allowed, _, err := c.AllowFixedWindow(ctx, []string{"write:ip:10.0.0.1", "write:user:u1"}, 2, time.Minute, now)
		if err != nil || !allowed {
			t.Fatalf("call %d expected allowed=true, got %v (%v)", i+1, allowed, err)
		}
	}
	// User u1 now at limit=2; even from a fresh IP 10.0.0.2, u1 is blocked AND 10.0.0.2's counter is rolled back
	allowed, retryAfter, err := clientB.AllowFixedWindow(ctx, []string{"write:ip:10.0.0.2", "write:user:u1"}, 2, time.Minute, now)
	if err != nil || allowed || retryAfter < 1 {
		t.Fatalf("expected u1 rate-limited across instances, got allowed=%v retryAfter=%d err=%v", allowed, retryAfter, err)
	}
	// User u2 on shared IP 10.0.0.2 still gets all 2 slots
	for i := 0; i < 2; i++ {
		ok, _, err := clientA.AllowFixedWindow(ctx, []string{"write:ip:10.0.0.2", "write:user:u2"}, 2, time.Minute, now)
		if err != nil || !ok {
			t.Fatalf("expected shared IP user u2 slot %d allowed, got %v (%v)", i+1, ok, err)
		}
	}

	// Pub/Sub wakeup across clientA -> clientB
	subCtx, cancelSub := context.WithCancel(ctx)
	defer cancelSub()
	received := make(chan string, 1)
	go func() {
		_ = clientB.Subscribe(subCtx, StatusChannel, func(msg string) {
			select {
			case received <- msg:
			default:
			}
		})
	}()
	time.Sleep(30 * time.Millisecond)
	if err := clientA.Publish(ctx, StatusChannel, "user:usr_42\nshare:tok_99"); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	select {
	case got := <-received:
		if got != "user:usr_42\nshare:tok_99" {
			t.Fatalf("unexpected pubsub payload %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for Redis Pub/Sub message")
	}
}
