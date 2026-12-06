package redisstore

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultDialTimeout = 2 * time.Second
	defaultIOTimeout   = 1500 * time.Millisecond
	defaultMaxIdle     = 8
	StatusChannel      = "pastebox:status"
)

type DialFunc func(ctx context.Context, network string, addr string) (net.Conn, error)

type Options struct {
	Addr        string
	Password    string
	DialTimeout time.Duration
	IOTimeout   time.Duration
	MaxIdle     int
	DialContext DialFunc
}

type Error struct {
	Message string
}

func (e *Error) Error() string {
	return "redis: " + e.Message
}

type respValue struct {
	kind   byte
	str    string
	num    int64
	bulk   string
	array  []respValue
	isNull bool
}

type pooledConn struct {
	conn net.Conn
	br   *bufio.Reader
	bw   *bufio.Writer
}

func (c *pooledConn) close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

type Client struct {
	opts Options

	mu     sync.Mutex
	closed bool
	idle   []*pooledConn
}

func New(opts Options) *Client {
	opts.Addr = strings.TrimSpace(opts.Addr)
	if opts.DialTimeout <= 0 {
		opts.DialTimeout = defaultDialTimeout
	}
	if opts.IOTimeout <= 0 {
		opts.IOTimeout = defaultIOTimeout
	}
	if opts.MaxIdle <= 0 {
		opts.MaxIdle = defaultMaxIdle
	}
	if opts.DialContext == nil {
		dialer := &net.Dialer{Timeout: opts.DialTimeout}
		opts.DialContext = dialer.DialContext
	}
	return &Client{opts: opts}
}

func (c *Client) Addr() string {
	if c == nil {
		return ""
	}
	return c.opts.Addr
}

func (c *Client) Configured() bool {
	return c != nil && c.opts.Addr != ""
}

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	c.closed = true
	idle := c.idle
	c.idle = nil
	c.mu.Unlock()
	for _, pc := range idle {
		pc.close()
	}
	return nil
}

func (c *Client) Ping(ctx context.Context) error {
	if !c.Configured() {
		return errors.New("redis address is not configured")
	}
	replies, err := c.pipeline(ctx, [][]string{{"PING"}})
	if err != nil {
		return err
	}
	if len(replies) != 1 {
		return errors.New("unexpected redis PING response")
	}
	val := replies[0]
	if (val.kind == '+' && strings.EqualFold(val.str, "PONG")) || (val.kind == '$' && strings.EqualFold(val.bulk, "PONG")) {
		return nil
	}
	return fmt.Errorf("unexpected redis PING reply: %q", val.str)
}

func (c *Client) Get(ctx context.Context, key string) (string, bool, error) {
	if !c.Configured() {
		return "", false, errors.New("redis is not configured")
	}
	replies, err := c.pipeline(ctx, [][]string{{"GET", key}})
	if err != nil {
		return "", false, err
	}
	if len(replies) != 1 || replies[0].isNull {
		return "", false, nil
	}
	return replies[0].bulk, true, nil
}

func (c *Client) SetPX(ctx context.Context, key string, value string, ttl time.Duration) error {
	if !c.Configured() {
		return errors.New("redis is not configured")
	}
	ms := ttl.Milliseconds()
	if ms <= 0 {
		ms = 1
	}
	_, err := c.pipeline(ctx, [][]string{{"SET", key, value, "PX", strconv.FormatInt(ms, 10)}})
	return err
}

func (c *Client) AllowFixedWindow(ctx context.Context, keys []string, limit int, window time.Duration, now time.Time) (bool, int, error) {
	if limit <= 0 || window <= 0 || len(keys) == 0 {
		return true, 0, nil
	}
	if !c.Configured() {
		return false, 0, errors.New("redis is not configured")
	}
	windowMS := window.Milliseconds()
	if windowMS <= 0 {
		windowMS = 1000
	}
	nowMS := now.UTC().UnixMilli()
	bucket := nowMS / windowMS
	expireMS := strconv.FormatInt(windowMS+1000, 10)

	scopedKeys := make([]string, len(keys))
	cmds := make([][]string, 0, len(keys)*2)
	for i, key := range keys {
		scoped := fmt.Sprintf("pastebox:rl:%s:%d", key, bucket)
		scopedKeys[i] = scoped
		cmds = append(cmds, []string{"INCR", scoped}, []string{"PEXPIRE", scoped, expireMS})
	}

	replies, err := c.pipeline(ctx, cmds)
	if err != nil {
		return false, 0, err
	}
	exceeded := false
	for i := 0; i < len(keys); i++ {
		incrReply := replies[i*2]
		if incrReply.kind != ':' {
			return false, 0, fmt.Errorf("unexpected INCR reply kind %q", incrReply.kind)
		}
		if incrReply.num > int64(limit) {
			exceeded = true
		}
	}
	if !exceeded {
		return true, 0, nil
	}

	// Roll back increments on denied multi-key checks so a rate-limited user
	// does not consume a shared NAT IP's remaining budget.
	rollbackCmds := make([][]string, 0, len(scopedKeys))
	for _, scoped := range scopedKeys {
		rollbackCmds = append(rollbackCmds, []string{"DECR", scoped})
	}
	_, _ = c.pipeline(ctx, rollbackCmds)

	remainingMS := (bucket+1)*windowMS - nowMS
	retryAfter := int((remainingMS + 999) / 1000)
	if retryAfter < 1 {
		retryAfter = 1
	}
	return false, retryAfter, nil
}

func (c *Client) Publish(ctx context.Context, channel string, message string) error {
	if !c.Configured() || strings.TrimSpace(channel) == "" {
		return nil
	}
	_, err := c.pipeline(ctx, [][]string{{"PUBLISH", channel, message}})
	return err
}

func (c *Client) Subscribe(ctx context.Context, channel string, handler func(string)) error {
	if !c.Configured() || strings.TrimSpace(channel) == "" || handler == nil {
		return nil
	}
	backoff := 100 * time.Millisecond
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := c.runSubscriptionSession(ctx, channel, handler)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			if backoff < 2*time.Second {
				backoff *= 2
			}
		}
	}
}

func (c *Client) runSubscriptionSession(ctx context.Context, channel string, handler func(string)) error {
	pc, err := c.dialNew(ctx)
	if err != nil {
		return err
	}
	stopDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			pc.close()
		case <-stopDone:
		}
	}()
	defer func() {
		close(stopDone)
		pc.close()
	}()

	_ = pc.conn.SetDeadline(time.Time{})
	if err := writeCommand(pc.bw, "SUBSCRIBE", channel); err != nil {
		return err
	}
	if err := pc.bw.Flush(); err != nil {
		return err
	}

	for {
		val, err := readReply(pc.br)
		if err != nil {
			return err
		}
		if val.kind != '*' || len(val.array) < 3 {
			continue
		}
		msgKind := val.array[0].stringValue()
		if strings.EqualFold(msgKind, "message") {
			handler(val.array[2].stringValue())
		}
	}
}

func (v respValue) stringValue() string {
	if v.kind == '$' {
		return v.bulk
	}
	return v.str
}

func (c *Client) acquire(ctx context.Context) (*pooledConn, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, errors.New("redis client is closed")
	}
	n := len(c.idle)
	if n > 0 {
		pc := c.idle[n-1]
		c.idle = c.idle[:n-1]
		c.mu.Unlock()
		return pc, nil
	}
	c.mu.Unlock()
	return c.dialNew(ctx)
}

func (c *Client) release(pc *pooledConn) {
	if pc == nil {
		return
	}
	_ = pc.conn.SetDeadline(time.Time{})
	c.mu.Lock()
	if c.closed || len(c.idle) >= c.opts.MaxIdle {
		c.mu.Unlock()
		pc.close()
		return
	}
	c.idle = append(c.idle, pc)
	c.mu.Unlock()
}

func (c *Client) dialNew(ctx context.Context) (*pooledConn, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	dialCtx, cancel := context.WithTimeout(ctx, c.opts.DialTimeout)
	defer cancel()
	conn, err := c.opts.DialContext(dialCtx, "tcp", c.opts.Addr)
	if err != nil {
		return nil, err
	}
	pc := &pooledConn{
		conn: conn,
		br:   bufio.NewReaderSize(conn, 4096),
		bw:   bufio.NewWriterSize(conn, 4096),
	}
	if c.opts.Password != "" {
		if err := c.applyDeadline(ctx, pc.conn); err != nil {
			pc.close()
			return nil, err
		}
		if err := writeCommand(pc.bw, "AUTH", c.opts.Password); err != nil {
			pc.close()
			return nil, err
		}
		if err := pc.bw.Flush(); err != nil {
			pc.close()
			return nil, err
		}
		if _, err := readReply(pc.br); err != nil {
			pc.close()
			return nil, err
		}
	}
	return pc, nil
}

func (c *Client) applyDeadline(ctx context.Context, conn net.Conn) error {
	deadline := time.Now().Add(c.opts.IOTimeout)
	if ctx != nil {
		if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
			deadline = ctxDeadline
		}
	}
	return conn.SetDeadline(deadline)
}

func (c *Client) pipeline(ctx context.Context, cmds [][]string) ([]respValue, error) {
	if len(cmds) == 0 {
		return nil, nil
	}
	// Retry once on a stale pooled connection before surfacing an error.
	for attempt := 0; attempt < 2; attempt++ {
		pc, err := c.acquire(ctx)
		if err != nil {
			return nil, err
		}
		replies, ioErr, cmdErr := c.execOnConn(ctx, pc, cmds)
		if ioErr != nil {
			pc.close()
			if attempt == 0 && ctx.Err() == nil {
				continue
			}
			return nil, ioErr
		}
		c.release(pc)
		if cmdErr != nil {
			return nil, cmdErr
		}
		return replies, nil
	}
	return nil, errors.New("redis pipeline failed")
}

func (c *Client) execOnConn(ctx context.Context, pc *pooledConn, cmds [][]string) ([]respValue, error, error) {
	if err := c.applyDeadline(ctx, pc.conn); err != nil {
		return nil, err, nil
	}
	for _, cmd := range cmds {
		if err := writeCommand(pc.bw, cmd...); err != nil {
			return nil, err, nil
		}
	}
	if err := pc.bw.Flush(); err != nil {
		return nil, err, nil
	}
	replies := make([]respValue, 0, len(cmds))
	var firstCmdErr error
	for range cmds {
		val, err := readReply(pc.br)
		if err != nil {
			var rErr *Error
			if errors.As(err, &rErr) {
				if firstCmdErr == nil {
					firstCmdErr = err
				}
				replies = append(replies, respValue{})
				continue
			}
			return nil, err, nil
		}
		replies = append(replies, val)
	}
	return replies, nil, firstCmdErr
}

func writeCommand(bw *bufio.Writer, args ...string) error {
	if _, err := bw.WriteString("*" + strconv.Itoa(len(args)) + "\r\n"); err != nil {
		return err
	}
	for _, arg := range args {
		if _, err := bw.WriteString("$" + strconv.Itoa(len(arg)) + "\r\n"); err != nil {
			return err
		}
		if _, err := bw.WriteString(arg + "\r\n"); err != nil {
			return err
		}
	}
	return nil
}

func readLine(br *bufio.Reader) (string, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	if len(line) < 2 || line[len(line)-2] != '\r' {
		return "", errors.New("malformed RESP line")
	}
	return line[:len(line)-2], nil
}

func readReply(br *bufio.Reader) (respValue, error) {
	prefix, err := br.ReadByte()
	if err != nil {
		return respValue{}, err
	}
	line, err := readLine(br)
	if err != nil {
		return respValue{}, err
	}
	switch prefix {
	case '+':
		return respValue{kind: '+', str: line}, nil
	case '-':
		return respValue{}, &Error{Message: line}
	case ':':
		n, convErr := strconv.ParseInt(line, 10, 64)
		if convErr != nil {
			return respValue{}, fmt.Errorf("invalid RESP integer %q: %w", line, convErr)
		}
		return respValue{kind: ':', num: n}, nil
	case '$':
		length, convErr := strconv.Atoi(line)
		if convErr != nil {
			return respValue{}, fmt.Errorf("invalid RESP bulk length %q: %w", line, convErr)
		}
		if length < 0 {
			return respValue{kind: '$', isNull: true}, nil
		}
		buf := make([]byte, length+2)
		if _, err := io.ReadFull(br, buf); err != nil {
			return respValue{}, err
		}
		if buf[length] != '\r' || buf[length+1] != '\n' {
			return respValue{}, errors.New("malformed RESP bulk trailer")
		}
		return respValue{kind: '$', bulk: string(buf[:length])}, nil
	case '*':
		count, convErr := strconv.Atoi(line)
		if convErr != nil {
			return respValue{}, fmt.Errorf("invalid RESP array count %q: %w", line, convErr)
		}
		if count < 0 {
			return respValue{kind: '*', isNull: true}, nil
		}
		items := make([]respValue, 0, count)
		for i := 0; i < count; i++ {
			item, itemErr := readReply(br)
			if itemErr != nil {
				return respValue{}, itemErr
			}
			items = append(items, item)
		}
		return respValue{kind: '*', array: items}, nil
	default:
		return respValue{}, fmt.Errorf("unknown RESP prefix %q", prefix)
	}
}
