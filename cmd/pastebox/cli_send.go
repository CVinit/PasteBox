package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type cliTransferItem struct {
	ItemID      string `json:"itemId"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type cliTransferEnvelope struct {
	Transfer struct {
		ID               string `json:"id"`
		PasteID          string `json:"pasteId"`
		PickupCode       string `json:"pickupCode"`
		ClaimQuota       int    `json:"claimQuota"`
		BurnAfterReading bool   `json:"burnAfterReading"`
		ExpiresAt        string `json:"expiresAt"`
		Items            []struct {
			ItemID string `json:"itemId"`
		} `json:"items"`
		Share *struct {
			Token     string `json:"token"`
			URL       string `json:"url"`
			ExpiresAt string `json:"expiresAt"`
		} `json:"share"`
	} `json:"transfer"`
}

func runSend(args []string, stdout io.Writer, stderr io.Writer) int {
	return runSendWithStdin(args, os.Stdin, stdout, stderr)
}

func runSendWithStdin(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("send", flag.ContinueOnError)
	fs.SetOutput(stderr)

	defaultURL := strings.TrimSpace(os.Getenv("PASTEBOX_API_URL"))
	if defaultURL == "" {
		defaultURL = strings.TrimSpace(os.Getenv("PASTEBOX_PUBLIC_URL"))
	}
	if defaultURL == "" {
		defaultURL = "http://localhost:8080"
	}
	defaultToken := strings.TrimSpace(os.Getenv("PASTEBOX_API_TOKEN"))

	apiURL := fs.String("url", defaultURL, "PasteBox base URL (or PASTEBOX_API_URL)")
	apiToken := fs.String("token", defaultToken, "Personal API token pbx_... (or PASTEBOX_API_TOKEN)")
	title := fs.String("title", "", "Optional transfer title")
	textBody := fs.String("text", "", "Text body to send (omit files to read from stdin when piped)")
	password := fs.String("password", "", "Optional share password")
	claims := fs.Int("claims", 1, "Anonymous claim quota (>= 1)")
	burn := fs.Bool("burn", false, "Destroy transfer after reading")
	expires := fs.String("expires", "24h", "Expiry duration (e.g. 1h, 24h, 7d or seconds)")
	jsonOut := fs.Bool("json", false, "Print machine-readable JSON output")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	token := strings.TrimSpace(*apiToken)
	if token == "" {
		fmt.Fprintln(stderr, "pastebox send: API token is required (--token or PASTEBOX_API_TOKEN)")
		return 2
	}
	baseURL := strings.TrimRight(strings.TrimSpace(*apiURL), "/")
	if baseURL == "" {
		fmt.Fprintln(stderr, "pastebox send: base URL is required (--url or PASTEBOX_API_URL)")
		return 2
	}
	expiresSeconds, err := parseSendExpiry(*expires)
	if err != nil || expiresSeconds <= 0 {
		fmt.Fprintf(stderr, "pastebox send: invalid --expires %q\n", *expires)
		return 2
	}
	if *claims < 1 {
		fmt.Fprintln(stderr, "pastebox send: --claims must be at least 1")
		return 2
	}

	filePaths := fs.Args()
	type localFile struct {
		path        string
		clientID    string
		fileName    string
		contentType string
		size        int64
	}
	files := make([]localFile, 0, len(filePaths))
	manifest := make([]cliTransferItem, 0, len(filePaths))
	for i, filePath := range filePaths {
		info, statErr := os.Stat(filePath)
		if statErr != nil {
			fmt.Fprintf(stderr, "pastebox send: %v\n", statErr)
			return 1
		}
		if info.IsDir() {
			fmt.Fprintf(stderr, "pastebox send: %q is a directory (pass files)\n", filePath)
			return 1
		}
		name := filepath.Base(filePath)
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
		if ct == "" {
			ct = "application/octet-stream"
		}
		clientID := fmt.Sprintf("cli-%d", i+1)
		files = append(files, localFile{
			path:        filePath,
			clientID:    clientID,
			fileName:    name,
			contentType: ct,
			size:        info.Size(),
		})
		manifest = append(manifest, cliTransferItem{
			ItemID:      clientID,
			FileName:    name,
			ContentType: ct,
			Size:        info.Size(),
		})
	}

	finalText := *textBody
	if len(files) == 0 && strings.TrimSpace(finalText) == "" && stdin != nil {
		data, readErr := io.ReadAll(io.LimitReader(stdin, 12*1024*1024))
		if readErr != nil {
			fmt.Fprintf(stderr, "pastebox send: read stdin: %v\n", readErr)
			return 1
		}
		finalText = string(data)
	}
	if len(files) == 0 && strings.TrimSpace(finalText) == "" {
		fmt.Fprintln(stderr, "pastebox send: provide at least one file or non-empty --text / stdin")
		return 2
	}

	var idemBuf [16]byte
	_, _ = rand.Read(idemBuf[:])
	idemKey := "cli-" + hex.EncodeToString(idemBuf[:])

	httpClient := &http.Client{Timeout: 0}
	ctx := context.Background()

	createPayload := map[string]any{
		"idempotencyKey":   idemKey,
		"expiresInSeconds": expiresSeconds,
		"password":         *password,
		"claimQuota":       *claims,
		"burnAfterReading": *burn,
		"items":            manifest,
	}
	if strings.TrimSpace(*title) != "" {
		createPayload["title"] = strings.TrimSpace(*title)
	}
	if finalText != "" {
		createPayload["text"] = finalText
	}

	var created cliTransferEnvelope
	if err := doCLITransferJSON(ctx, httpClient, http.MethodPost, baseURL+"/api/v1/transfers", token, createPayload, &created); err != nil {
		fmt.Fprintf(stderr, "pastebox send: create transfer: %v\n", err)
		return 1
	}

	itemIDByClient := make(map[string]string, len(created.Transfer.Items))
	for _, item := range created.Transfer.Items {
		itemIDByClient[item.ItemID] = item.ItemID
	}

	for _, file := range files {
		itemID := itemIDByClient[file.clientID]
		if itemID == "" {
			fmt.Fprintf(stderr, "pastebox send: server did not return item ID for %s\n", file.fileName)
			return 1
		}
		if err := uploadCLITransferFile(ctx, httpClient, baseURL, token, created.Transfer.ID, itemID, file.path, file.fileName); err != nil {
			_ = doCLITransferJSON(ctx, httpClient, http.MethodPost, fmt.Sprintf("%s/api/v1/transfers/%s/cancel", baseURL, created.Transfer.ID), token, map[string]any{}, nil)
			fmt.Fprintf(stderr, "pastebox send: upload %s: %v\n", file.fileName, err)
			return 1
		}
	}

	var published cliTransferEnvelope
	if err := doCLITransferJSON(ctx, httpClient, http.MethodPost, fmt.Sprintf("%s/api/v1/transfers/%s/publish", baseURL, created.Transfer.ID), token, map[string]any{}, &published); err != nil {
		fmt.Fprintf(stderr, "pastebox send: publish transfer: %v\n", err)
		return 1
	}

	shareURL := ""
	expiresAt := published.Transfer.ExpiresAt
	if published.Transfer.Share != nil {
		shareURL = published.Transfer.Share.URL
		if published.Transfer.Share.ExpiresAt != "" {
			expiresAt = published.Transfer.Share.ExpiresAt
		}
	}

	if *jsonOut {
		out, _ := json.MarshalIndent(map[string]any{
			"transferId":       published.Transfer.ID,
			"pasteId":          published.Transfer.PasteID,
			"shareUrl":         shareURL,
			"pickupCode":       published.Transfer.PickupCode,
			"expiresAt":        expiresAt,
			"claimQuota":       published.Transfer.ClaimQuota,
			"burnAfterReading": published.Transfer.BurnAfterReading,
		}, "", "  ")
		fmt.Fprintln(stdout, string(out))
		return 0
	}

	fmt.Fprintf(stdout, "Share URL:   %s\n", shareURL)
	if published.Transfer.PickupCode != "" {
		fmt.Fprintf(stdout, "Pickup code: %s\n", published.Transfer.PickupCode)
	}
	fmt.Fprintf(stdout, "Expires at:  %s\n", expiresAt)
	return 0
}

func parseSendExpiry(raw string) (int64, error) {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return 24 * 3600, nil
	}
	if secs, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return secs, nil
	}
	if strings.HasSuffix(trimmed, "d") {
		days, err := strconv.ParseInt(strings.TrimSuffix(trimmed, "d"), 10, 64)
		if err != nil {
			return 0, err
		}
		return days * 24 * 3600, nil
	}
	dur, err := time.ParseDuration(trimmed)
	if err != nil {
		return 0, err
	}
	return int64(dur.Seconds()), nil
}

func doCLITransferJSON(ctx context.Context, client *http.Client, method string, endpoint string, token string, body any, target any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, method, endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(respBytes, &apiErr)
		if apiErr.Message != "" {
			return fmt.Errorf("%s (%s)", apiErr.Message, apiErr.Error)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	if target != nil && len(bytes.TrimSpace(respBytes)) > 0 {
		return json.Unmarshal(respBytes, target)
	}
	return nil
}

func uploadCLITransferFile(ctx context.Context, client *http.Client, baseURL string, token string, transferID string, itemID string, filePath string, fileName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		defer file.Close()
		part, createErr := mw.CreateFormFile("file", fileName)
		if createErr != nil {
			_ = pw.CloseWithError(createErr)
			return
		}
		if _, copyErr := io.Copy(part, file); copyErr != nil {
			_ = pw.CloseWithError(copyErr)
			return
		}
		if closeErr := mw.Close(); closeErr != nil {
			_ = pw.CloseWithError(closeErr)
			return
		}
		_ = pw.Close()
	}()

	endpoint := fmt.Sprintf("%s/api/v1/transfers/%s/items/%s", baseURL, transferID, itemID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, pr)
	if err != nil {
		_ = pr.Close()
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(respBytes, &apiErr)
		if apiErr.Message != "" {
			return fmt.Errorf("%s (%s)", apiErr.Message, apiErr.Error)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}
