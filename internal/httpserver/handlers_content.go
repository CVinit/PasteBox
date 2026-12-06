package httpserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"pastebox/internal/app"
)

type shareAccessGrant struct {
	ViewerID  string `json:"viewerId,omitempty"`
	ExpiresAt int64  `json:"exp"`
}

func (s *Server) listPastes(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.app.ListPastesWithContext(r.Context(), user.ID, app.ListOptions{
		Query:  r.URL.Query().Get("query"),
		Filter: r.URL.Query().Get("filter"),
		Tag:    r.URL.Query().Get("tag"),
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pastes": items})
}

func parseListQueryInt(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 {
		return 0
	}
	return parsed
}

func (s *Server) createPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req pasteRequest
	if !s.decodePasteBody(w, r, &req) {
		return
	}
	paste, err := s.app.CreatePasteWithContext(r.Context(), user.ID, app.PasteInput{
		Title:            req.Title,
		Text:             req.Text,
		Tags:             req.Tags,
		Pinned:           req.Pinned,
		Favorite:         req.Favorite,
		ExpiresInSeconds: req.ExpiresInSeconds,
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("paste created", "user_id", user.ID, "paste_id", paste.ID, "text_bytes", len([]byte(req.Text)), "tag_count", len(paste.Tags), "attachment_count", len(paste.Attachments))
	writeJSON(w, http.StatusCreated, paste)
}

func (s *Server) createGuestPaste(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GuestToken       string   `json:"guestToken"`
		Title            string   `json:"title"`
		Text             string   `json:"text"`
		Tags             []string `json:"tags"`
		ExpiresInSeconds int64    `json:"expiresInSeconds"`
		TurnstileToken   string   `json:"turnstileToken"`
	}
	if !s.decodePasteBody(w, r, &req) {
		return
	}
	token, paste, err := s.app.CreateGuestPasteWithContext(r.Context(), app.GuestCreatePasteInput{
		Token:            firstNonEmpty(req.GuestToken, guestTokenFromRequest(r)),
		Title:            req.Title,
		Text:             req.Text,
		Tags:             req.Tags,
		ExpiresInSeconds: req.ExpiresInSeconds,
		TurnstileToken:   req.TurnstileToken,
		RemoteIP:         s.clientIP(r),
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("guest paste created", "paste_id", paste.ID, "text_bytes", len([]byte(req.Text)), "tag_count", len(paste.Tags), "attachment_count", len(paste.Attachments))
	writeJSON(w, http.StatusCreated, map[string]any{"guestToken": token, "paste": paste})
}

func (s *Server) getPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	paste, err := s.app.GetPasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, paste)
}

func (s *Server) updatePaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req pastePatchRequest
	if !s.decodePasteBody(w, r, &req) {
		return
	}
	paste, err := s.app.UpdatePasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"), app.PastePatch{
		Title:    req.Title,
		Text:     req.Text,
		Tags:     req.Tags,
		HasTags:  req.Tags != nil,
		Pinned:   req.Pinned,
		Favorite: req.Favorite,
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("paste updated", "user_id", user.ID, "paste_id", paste.ID, "text_changed", req.Text != nil, "tag_count", len(paste.Tags), "attachment_count", len(paste.Attachments))
	writeJSON(w, http.StatusOK, paste)
}

func (s *Server) deletePaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.DeletePasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) extendPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		ExpiresInSeconds int64 `json:"expiresInSeconds"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	paste, err := s.app.ExtendPasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"), req.ExpiresInSeconds)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, paste)
}

func (s *Server) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	pasteID := chi.URLParam(r, "pasteID")
	preflight, err := s.app.PreflightAttachmentUploadWithContext(r.Context(), user.ID, pasteID)
	if s.handleErr(w, err) {
		return
	}
	upload, _, err := readAttachmentMultipart(r, preflight.MaxBytes)
	if err != nil {
		if s.handleErr(w, err) {
			return
		}
		return
	}
	defer upload.Close()
	attachment, err := s.app.AddPreparedAttachmentWithContext(r.Context(), user.ID, pasteID, upload)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("attachment uploaded", "user_id", user.ID, "paste_id", attachment.PasteID, "attachment_id", attachment.ID, "size", attachment.Size, "content_type", attachment.ContentType)
	writeJSON(w, http.StatusCreated, attachment)
}

func (s *Server) uploadGuestAttachment(w http.ResponseWriter, r *http.Request) {
	pasteID := chi.URLParam(r, "pasteID")
	var preflight app.AttachmentUploadPreflight
	upload, err := guestUploadMultipart(r, func(token string, turnstileToken string) (int64, error) {
		resolved, resolveErr := s.app.PreflightGuestAttachmentUpload(r.Context(), token, pasteID, turnstileToken, s.clientIP(r))
		if resolveErr != nil {
			return 0, resolveErr
		}
		preflight = resolved
		return resolved.MaxBytes, nil
	})
	if err != nil {
		if s.handleErr(w, err) {
			return
		}
		return
	}
	defer upload.Close()
	attachment, err := s.app.AddPreflightedGuestAttachmentWithContext(r.Context(), preflight, upload)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("guest attachment uploaded", "paste_id", attachment.PasteID, "attachment_id", attachment.ID, "size", attachment.Size, "content_type", attachment.ContentType)
	writeJSON(w, http.StatusCreated, attachment)
}

func (s *Server) createGuestShare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GuestToken       string `json:"guestToken"`
		Password         string `json:"password"`
		MaxVisits        int    `json:"maxVisits"`
		MaxDownloads     int    `json:"maxDownloads"`
		ExpiresInSeconds int64  `json:"expiresInSeconds"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	share, err := s.app.CreateGuestShareWithContext(r.Context(),
		firstNonEmpty(req.GuestToken, guestTokenFromRequest(r)),
		chi.URLParam(r, "pasteID"),
		app.ShareInput{
			Password:         req.Password,
			LoginRequired:    false,
			MaxVisits:        req.MaxVisits,
			MaxDownloads:     req.MaxDownloads,
			ExpiresInSeconds: req.ExpiresInSeconds,
		},
	)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, share)
}

func (s *Server) downloadAttachment(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	download, err := s.app.OpenAttachmentRangeWithContext(r.Context(), user.ID, chi.URLParam(r, "attachmentID"), r.Header.Get("Range"), true)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("attachment download opened", "user_id", user.ID, "attachment_id", download.Attachment.ID, "size", download.Size, "partial", download.Partial, "redirected", download.RedirectURL != "", "content_type", download.Attachment.ContentType)
	s.writeDownloadStream(w, download)
}

func (s *Server) createShare(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Password         string `json:"password"`
		LoginRequired    bool   `json:"loginRequired"`
		MaxVisits        int    `json:"maxVisits"`
		MaxDownloads     int    `json:"maxDownloads"`
		ExpiresInSeconds int64  `json:"expiresInSeconds"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	share, err := s.app.CreateShareWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"), app.ShareInput{
		Password:         req.Password,
		LoginRequired:    req.LoginRequired,
		MaxVisits:        req.MaxVisits,
		MaxDownloads:     req.MaxDownloads,
		ExpiresInSeconds: req.ExpiresInSeconds,
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("share created", "user_id", user.ID, "paste_id", share.PasteID, "share_id", share.ID, "login_required", share.LoginRequired, "has_password", share.HasPassword)
	writeJSON(w, http.StatusCreated, share)
}

func (s *Server) listShares(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	shares, err := s.app.ListSharesWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shares": shares})
}

func (s *Server) revokeShare(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.RevokeShareWithContext(r.Context(), user.ID, chi.URLParam(r, "shareID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func (s *Server) accessShare(w http.ResponseWriter, r *http.Request) {
	viewerID := s.optionalUserID(r)
	token := chi.URLParam(r, "token")
	var req struct {
		Password string `json:"password"`
	}
	if !s.decodeOptionalLimited(w, r, &req, shareAccessBodyLimitBytes) {
		return
	}
	paste, share, transfer, err := s.app.AccessShareWithTransferContext(r.Context(), token, req.Password, viewerID, s.transferClaimToken(r))
	if s.handleErr(w, err) {
		return
	}
	grantViewerID := ""
	if share.LoginRequired {
		grantViewerID = viewerID
	}
	s.setShareAccessCookie(w, r, token, grantViewerID)
	s.logger.Debug("share access granted", "share_id", share.ID, "paste_id", share.PasteID, "viewer_authenticated", viewerID != "", "login_required", share.LoginRequired, "has_password", share.HasPassword, "transfer_backed", transfer != nil)
	body := map[string]any{"paste": paste, "share": share}
	if transfer != nil {
		// The claim state travels with the page so the recipient can see how
		// many claims are left without any read spending one.
		body["transfer"] = transfer
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) downloadSharedAttachment(w http.ResponseWriter, r *http.Request) {
	viewerID := s.optionalUserID(r)
	token := chi.URLParam(r, "token")
	// A transfer-backed share is served only to a live claim session; a legacy
	// share keeps the short-lived page-access grant. The app decides which one
	// applies, so the 15-minute grant is never a way around the claim quota.
	download, err := s.app.OpenSharedAttachmentRangeWithClaimOrAccessGrantContext(
		r.Context(),
		token,
		s.transferClaimToken(r),
		s.validShareAccessCookie(r, token, viewerID),
		chi.URLParam(r, "attachmentID"),
		viewerID,
		r.Header.Get("Range"),
		true,
	)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("shared attachment download opened", "attachment_id", download.Attachment.ID, "share_token_route", "/api/v1/shares/{token}/attachments/{attachmentID}/download", "viewer_authenticated", viewerID != "", "size", download.Size, "partial", download.Partial, "redirected", download.RedirectURL != "")
	s.writeDownloadStream(w, download)
}

func (s *Server) downloadPasteArchive(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	archive, err := s.app.OpenPasteArchiveWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))
	if s.handleErr(w, err) {
		return
	}
	s.writeArchiveStream(w, archive)
}

func (s *Server) downloadSharedArchive(w http.ResponseWriter, r *http.Request) {
	viewerID := s.optionalUserID(r)
	token := chi.URLParam(r, "token")
	archive, err := s.app.OpenSharedPasteArchiveWithClaimOrAccessGrantContext(
		r.Context(),
		token,
		s.transferClaimToken(r),
		s.validShareAccessCookie(r, token, viewerID),
		viewerID,
	)
	if s.handleErr(w, err) {
		return
	}
	s.writeArchiveStream(w, archive)
}

func (s *Server) writeArchiveStream(w http.ResponseWriter, archive app.ArchiveDownload) {
	if archive.Body != nil {
		defer archive.Body.Close()
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", formatAttachmentDisposition(archive.FileName))
	w.WriteHeader(http.StatusOK)
	if archive.Body != nil {
		_, _ = io.Copy(w, archive.Body)
	}
}

type pasteRequest struct {
	Title            string   `json:"title"`
	Text             string   `json:"text"`
	Tags             []string `json:"tags"`
	Pinned           bool     `json:"pinned"`
	Favorite         bool     `json:"favorite"`
	ExpiresInSeconds int64    `json:"expiresInSeconds"`
}

type pastePatchRequest struct {
	Title    *string  `json:"title"`
	Text     *string  `json:"text"`
	Tags     []string `json:"tags"`
	Pinned   *bool    `json:"pinned"`
	Favorite *bool    `json:"favorite"`
}

const maxPasteBodyJSONBytes int64 = 12 << 20

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func guestTokenFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(guestTokenHeaderName))
}

func turnstileTokenFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(turnstileTokenHeaderName))
}

func (s *Server) setShareAccessCookie(w http.ResponseWriter, r *http.Request, token string, viewerID string) {
	s.setShareAccessCookieUntil(w, r, token, viewerID, time.Now().UTC().Add(shareAccessCookieTTL))
}

// setShareAccessCookieUntil hands the page grant to a caller that already
// earned it, with an explicit expiry. The grant proves only that this browser
// may read the share's state and, for a legacy share, its attachments; it never
// authorizes a transfer-backed download, which still needs a live claim.
func (s *Server) setShareAccessCookieUntil(w http.ResponseWriter, r *http.Request, token string, viewerID string, expiresAt time.Time) {
	if token == "" || !expiresAt.After(time.Now().UTC()) {
		return
	}
	payload, err := json.Marshal(shareAccessGrant{ViewerID: viewerID, ExpiresAt: expiresAt.Unix()})
	if err != nil {
		return
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	http.SetCookie(w, &http.Cookie{
		Name:     shareAccessCookieName,
		Value:    encoded + "." + s.signShareAccessGrant(token, encoded),
		Path:     shareAccessCookiePath(token),
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) validShareAccessCookie(r *http.Request, token string, viewerID string) bool {
	cookie, err := r.Cookie(shareAccessCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	payload, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok || payload == "" || signature == "" {
		return false
	}
	want := s.signShareAccessGrant(token, payload)
	if subtle.ConstantTimeCompare([]byte(signature), []byte(want)) != 1 {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return false
	}
	var grant shareAccessGrant
	if err := json.Unmarshal(raw, &grant); err != nil {
		return false
	}
	if grant.ExpiresAt <= time.Now().UTC().Unix() {
		return false
	}
	return grant.ViewerID == "" || grant.ViewerID == viewerID
}

func (s *Server) signShareAccessGrant(token string, payload string) string {
	mac := hmac.New(sha256.New, []byte(s.currentConfig().CSRFSecret))
	_, _ = mac.Write([]byte("share-access\n"))
	_, _ = mac.Write([]byte(token))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// shareAccessCookiePath scopes the page grant to the share it belongs to. The
// grant covers the share's whole subtree rather than only the download path, so
// the status stream of the same page is authorized by the grant the page
// already earned and no second credential has to be introduced.
func shareAccessCookiePath(token string) string {
	return "/api/v1/shares/" + url.PathEscape(token)
}

// grantSenderShareAccess hands a sender the same page grant a recipient earns
// by opening the link, so the success page watches its own send over the
// credential-scoped status stream instead of needing a second protocol. The
// grant is bounded by the send's own lifetime and by senderShareGrantTTL, and
// it grants nothing a recipient of the same link could not already read.
func (s *Server) grantSenderShareAccess(w http.ResponseWriter, r *http.Request, share app.ShareView, viewerID string) {
	grantViewerID := ""
	if share.LoginRequired {
		grantViewerID = viewerID
	}
	now := time.Now().UTC()
	expiresAt := now.Add(senderShareGrantTTL)
	// The grant outlives the send by a bounded grace period, so the sender can
	// still watch the terminal state of a send whose lifetime just ran out.
	if grace := share.ExpiresAt.Add(senderShareGrantGrace); grace.Before(expiresAt) {
		expiresAt = grace
	}
	if expiresAt.Before(now) {
		expiresAt = now
	}
	s.setShareAccessCookieUntil(w, r, share.Token, grantViewerID, expiresAt)
}

func (s *Server) writeDownloadStream(w http.ResponseWriter, download app.AttachmentDownload) {
	if download.Body != nil {
		defer download.Body.Close()
	}
	attachment := download.Attachment
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if download.ETag != "" {
		w.Header().Set("ETag", download.ETag)
	} else if attachment.SHA256 != "" {
		w.Header().Set("ETag", `"`+attachment.SHA256+`"`)
	}
	if download.RedirectURL != "" {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Location", download.RedirectURL)
		w.WriteHeader(http.StatusTemporaryRedirect)
		return
	}
	contentType := attachment.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", formatAttachmentDisposition(attachment.FileName))
	if download.Size >= 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(download.Size, 10))
	}
	if download.Partial {
		if download.ContentRange != "" {
			w.Header().Set("Content-Range", download.ContentRange)
		}
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if download.Body != nil {
		_, _ = io.Copy(w, download.Body)
	}
}

func formatAttachmentDisposition(fileName string) string {
	return app.FormatAttachmentDisposition(fileName)
}

// guestUploadMultipart runs the guest credential handshake shared by guest
// attachment and guest transfer-item uploads. Credentials may arrive as headers
// or as multipart fields written before the file part, so resolve runs before
// any file bytes are read and the caller keeps the resolved preflight.
func guestUploadMultipart(r *http.Request, resolve func(token string, turnstileToken string) (int64, error)) (*app.PreparedAttachmentUpload, error) {
	headerToken := guestTokenFromRequest(r)
	headerTurnstileToken := turnstileTokenFromRequest(r)
	preflightReady := false
	var maxBytes int64
	if headerToken != "" {
		limit, err := resolve(headerToken, headerTurnstileToken)
		if err == nil {
			maxBytes, preflightReady = limit, true
		} else if appErr, ok := err.(*app.Error); !ok || appErr.Code != "turnstile_required" || headerTurnstileToken != "" {
			return nil, err
		}
	}
	upload, _, err := readAttachmentMultipartWithPreflight(r, func(fields map[string]string) (int64, error) {
		if preflightReady {
			return maxBytes, nil
		}
		token := firstNonEmpty(headerToken, fields["guestToken"])
		if token == "" {
			return 0, app.E(http.StatusBadRequest, "guest_upload_credentials_before_file", "guest token must be sent in X-PasteBox-Guest-Token or a multipart field before the file")
		}
		turnstileToken := firstNonEmpty(headerTurnstileToken, fields["turnstileToken"])
		limit, resolveErr := resolve(token, turnstileToken)
		if appErr, ok := resolveErr.(*app.Error); ok && appErr.Code == "turnstile_required" && turnstileToken == "" {
			return 0, app.E(http.StatusBadRequest, "guest_upload_credentials_before_file", "Turnstile token must be sent in X-PasteBox-Turnstile-Token or a multipart field before the file")
		}
		if resolveErr != nil {
			return 0, resolveErr
		}
		preflightReady = true
		maxBytes = limit
		return maxBytes, nil
	})
	if err != nil {
		return nil, err
	}
	return upload, nil
}

func readAttachmentMultipart(r *http.Request, maxBytes int64) (*app.PreparedAttachmentUpload, map[string]string, error) {
	return readAttachmentMultipartWithPreflight(r, func(map[string]string) (int64, error) {
		return maxBytes, nil
	})
}

// explainUploadLimit rewrites the streaming reader's generic size error into
// the limit that actually produced the byte budget, so a multi-file send that
// runs out of total size is not reported as a single oversized file.
func explainUploadLimit(limitExceeded *app.Error, err error) error {
	appErr, ok := err.(*app.Error)
	if !ok || appErr.Code != "file_too_large" || limitExceeded == nil || limitExceeded.Code == "file_too_large" {
		return err
	}
	return limitExceeded
}

func readAttachmentMultipartWithPreflight(r *http.Request, preflight func(map[string]string) (int64, error)) (*app.PreparedAttachmentUpload, map[string]string, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, nil, app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
	}
	fields := map[string]string{}
	var upload *app.PreparedAttachmentUpload
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			if upload != nil {
				_ = upload.Close()
			}
			return nil, nil, app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
		}
		if part.FormName() == "file" && upload == nil {
			maxBytes, preflightErr := preflight(fields)
			if preflightErr != nil {
				_ = part.Close()
				return nil, nil, preflightErr
			}
			upload, err = app.PrepareAttachmentUploadWithLimit(part.FileName(), part.Header.Get("Content-Type"), part, maxBytes)
			_ = part.Close()
			if err != nil {
				return nil, nil, err
			}
			continue
		}
		if part.FormName() != "" && part.FileName() == "" {
			value, err := readMultipartField(part)
			_ = part.Close()
			if err != nil {
				if upload != nil {
					_ = upload.Close()
				}
				return nil, nil, err
			}
			fields[part.FormName()] = value
			continue
		}
		_ = part.Close()
	}
	if upload == nil {
		return nil, nil, app.E(http.StatusBadRequest, "missing_file", "file is required")
	}
	return upload, fields, nil
}

func readMultipartField(part *multipart.Part) (string, error) {
	const maxMultipartFieldBytes = 64 * 1024
	data, err := io.ReadAll(io.LimitReader(part, maxMultipartFieldBytes+1))
	if err != nil {
		return "", app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
	}
	if len(data) > maxMultipartFieldBytes {
		return "", app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
	}
	return string(data), nil
}
