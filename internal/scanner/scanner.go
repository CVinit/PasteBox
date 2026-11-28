package scanner

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

type Verdict string

const (
	VerdictClean     Verdict = "clean"
	VerdictMalicious Verdict = "malicious"
	VerdictFailed    Verdict = "scan_failed"
)

type Scanner interface {
	Scan(ctx context.Context, fileName string, contentType string, content []byte) (app.ScanResult, error)
}

type Dynamic struct {
	mu      sync.RWMutex
	scanner Scanner
}

func NewDynamic() *Dynamic {
	return &Dynamic{scanner: Heuristic{}}
}

func (s *Dynamic) Update(cfg config.ScannerConfig) error {
	next, err := New(cfg)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.scanner = next
	s.mu.Unlock()
	return nil
}

func (s *Dynamic) Scan(ctx context.Context, fileName string, contentType string, content []byte) (app.ScanResult, error) {
	s.mu.RLock()
	current := s.scanner
	s.mu.RUnlock()
	if current == nil {
		return app.ScanResult{}, fmt.Errorf("scanner is not configured")
	}
	return current.Scan(ctx, fileName, contentType, content)
}

func (s *Dynamic) ScanStream(ctx context.Context, fileName string, contentType string, content io.Reader, size int64) (app.ScanResult, error) {
	if content == nil {
		return app.ScanResult{}, fmt.Errorf("scanner content is missing")
	}
	s.mu.RLock()
	current := s.scanner
	s.mu.RUnlock()
	if current == nil {
		return app.ScanResult{}, fmt.Errorf("scanner is not configured")
	}
	if streaming, ok := current.(interface {
		ScanStream(context.Context, string, string, io.Reader, int64) (app.ScanResult, error)
	}); ok {
		return streaming.ScanStream(ctx, fileName, contentType, content, size)
	}
	const legacyScanMemoryLimit = 64 << 20
	buffer, err := io.ReadAll(io.LimitReader(content, legacyScanMemoryLimit+1))
	if err != nil {
		return app.ScanResult{}, fmt.Errorf("read scanner content: %w", err)
	}
	if len(buffer) > legacyScanMemoryLimit {
		return app.ScanResult{}, fmt.Errorf("legacy scanner cannot buffer attachments larger than %d bytes", legacyScanMemoryLimit)
	}
	return current.Scan(ctx, fileName, contentType, buffer)
}

func New(cfg config.ScannerConfig) (Scanner, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Provider)) {
	case "", "heuristic":
		return Heuristic{}, nil
	case "clamav":
		timeout := time.Duration(cfg.ClamAV.Timeout) * time.Second
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		addr := strings.TrimSpace(cfg.ClamAV.Addr)
		if addr == "" {
			return nil, errors.New("PASTEBOX_CLAMAV_ADDR is required when PASTEBOX_SCANNER_PROVIDER=clamav")
		}
		return ClamAV{Addr: addr, Timeout: timeout}, nil
	default:
		return nil, fmt.Errorf("unsupported scanner provider %q", cfg.Provider)
	}
}

type Heuristic struct{}

func (Heuristic) Scan(_ context.Context, fileName string, contentType string, _ []byte) (app.ScanResult, error) {
	return heuristicResult(fileName, contentType), nil
}

func (Heuristic) ScanStream(_ context.Context, fileName string, contentType string, _ io.Reader, _ int64) (app.ScanResult, error) {
	return heuristicResult(fileName, contentType), nil
}

func heuristicResult(fileName string, contentType string) app.ScanResult {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".exe", ".bat", ".cmd", ".scr", ".msi":
		return app.ScanResult{Status: string(VerdictMalicious), Risk: "executable_file"}
	}
	if strings.Contains(strings.ToLower(contentType), "html") || strings.Contains(strings.ToLower(contentType), "svg") {
		return app.ScanResult{Status: string(VerdictClean), Risk: "render_as_download_only"}
	}
	return app.ScanResult{Status: string(VerdictClean)}
}

type ClamAV struct {
	Addr    string
	Timeout time.Duration
}

func (c ClamAV) Scan(ctx context.Context, fileName string, contentType string, content []byte) (app.ScanResult, error) {
	return c.ScanStream(ctx, fileName, contentType, bytes.NewReader(content), int64(len(content)))
}

func (c ClamAV) ScanStream(ctx context.Context, fileName string, contentType string, reader io.Reader, _ int64) (app.ScanResult, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", c.Addr)
	if err != nil {
		return app.ScanResult{}, fmt.Errorf("connect clamav: %w", err)
	}
	defer conn.Close()
	stopCancel := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopCancel()

	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetDeadline(deadline)

	if _, err := io.WriteString(conn, "zINSTREAM\x00"); err != nil {
		return app.ScanResult{}, fmt.Errorf("start clamav stream: %w", err)
	}
	var size [4]byte
	buf := make([]byte, 128*1024)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			binary.BigEndian.PutUint32(size[:], uint32(n))
			if _, err := conn.Write(size[:]); err != nil {
				return app.ScanResult{}, clamAVWriteError("write clamav chunk size", conn, err)
			}
			if _, err := conn.Write(buf[:n]); err != nil {
				return app.ScanResult{}, clamAVWriteError("write clamav chunk", conn, err)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return app.ScanResult{}, fmt.Errorf("read scan content: %w", readErr)
		}
	}
	binary.BigEndian.PutUint32(size[:], 0)
	if _, err := conn.Write(size[:]); err != nil {
		return app.ScanResult{}, clamAVWriteError("finish clamav stream", conn, err)
	}
	response, err := io.ReadAll(io.LimitReader(conn, 4096))
	if err != nil {
		return app.ScanResult{}, fmt.Errorf("read clamav response: %w", err)
	}
	return parseClamAVResponse(string(response), fileName, contentType)
}

// PingClamAV verifies that clamd is accepting commands by sending zPING\0 and
// checking for a PONG response.
func PingClamAV(ctx context.Context, addr string, timeout time.Duration) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return errors.New("PASTEBOX_CLAMAV_ADDR is required when PASTEBOX_SCANNER_PROVIDER=clamav")
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("connect clamav: %w", err)
	}
	defer conn.Close()
	stopCancel := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopCancel()

	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetDeadline(deadline)

	if _, err := io.WriteString(conn, "zPING\x00"); err != nil {
		return fmt.Errorf("ping clamav: %w", err)
	}
	response, err := io.ReadAll(io.LimitReader(conn, 128))
	if err != nil {
		return fmt.Errorf("read clamav ping response: %w", err)
	}
	trimmed := trimClamAVResponse(string(response))
	if trimmed != "PONG" {
		return fmt.Errorf("unexpected clamav ping response %q", trimmed)
	}
	return nil
}

func clamAVWriteError(op string, conn net.Conn, writeErr error) error {
	_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	reply, _ := io.ReadAll(io.LimitReader(conn, 512))
	if trimmed := trimClamAVResponse(string(reply)); trimmed != "" {
		return fmt.Errorf("%s: clamav replied %q: %w", op, trimmed, writeErr)
	}
	return fmt.Errorf("%s: %w", op, writeErr)
}

func trimClamAVResponse(response string) string {
	return strings.Trim(response, " \t\r\n\x00")
}

func parseClamAVResponse(response string, fileName string, contentType string) (app.ScanResult, error) {
	trimmed := trimClamAVResponse(response)
	if strings.Contains(trimmed, " FOUND") {
		risk := "malware_detected"
		if parts := strings.Split(trimmed, ":"); len(parts) > 1 {
			detail := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(parts[len(parts)-1]), "FOUND"))
			if detail != "" {
				risk = sanitizeRisk(detail)
			}
		}
		return app.ScanResult{Status: string(VerdictMalicious), Risk: risk}, nil
	}
	if strings.Contains(trimmed, " OK") || strings.HasSuffix(trimmed, "OK") {
		return Heuristic{}.Scan(context.Background(), fileName, contentType, nil)
	}
	return app.ScanResult{}, fmt.Errorf("unexpected clamav response %q", trimmed)
}

func sanitizeRisk(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, value)
	value = strings.Trim(value, "_")
	if value == "" {
		return "malware_detected"
	}
	return value
}
