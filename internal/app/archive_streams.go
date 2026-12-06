package app

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type ArchiveDownload struct {
	FileName string
	Body     io.ReadCloser
}

var precompressedZipExtensions = map[string]struct{}{
	".zip": {}, ".gz": {}, ".tgz": {}, ".bz2": {}, ".xz": {}, ".zst": {}, ".7z": {}, ".rar": {},
	".png": {}, ".jpg": {}, ".jpeg": {}, ".webp": {}, ".gif": {}, ".avif": {}, ".heic": {},
	".mp4": {}, ".mov": {}, ".webm": {}, ".mkv": {}, ".avi": {},
	".mp3": {}, ".aac": {}, ".flac": {}, ".ogg": {}, ".m4a": {},
	".pdf": {}, ".woff": {}, ".woff2": {},
}

func zipMethodForFileName(name string) uint16 {
	ext := strings.ToLower(filepath.Ext(name))
	if _, ok := precompressedZipExtensions[ext]; ok {
		return zip.Store
	}
	return zip.Deflate
}

func safeArchiveBaseName(title string, fallbackID string) string {
	cleaned := strings.TrimSpace(title)
	cleaned = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|', '\r', '\n', '\t':
			return '-'
		default:
			if r < 0x20 {
				return -1
			}
			return r
		}
	}, cleaned)
	cleaned = strings.Trim(cleaned, ". -_")
	if cleaned == "" {
		cleaned = fallbackID
	}
	if cleaned == "" {
		cleaned = "pastebox-files"
	}
	runes := []rune(cleaned)
	if len(runes) > 64 {
		cleaned = string(runes[:64])
	}
	return cleaned + ".zip"
}

func sanitizeZipEntryName(raw string, index int) string {
	base := strings.ReplaceAll(raw, "\\", "/")
	base = filepath.Base(base)
	base = strings.TrimSpace(strings.Trim(base, "/."))
	if base == "" || base == "." || base == ".." {
		base = fmt.Sprintf("file-%d", index+1)
	}
	return base
}

func uniqueZipEntryNames(attachments []Attachment) []string {
	used := make(map[string]int, len(attachments))
	names := make([]string, len(attachments))
	for i, att := range attachments {
		clean := sanitizeZipEntryName(att.FileName, i)
		lower := strings.ToLower(clean)
		count := used[lower]
		used[lower] = count + 1
		if count == 0 {
			names[i] = clean
			continue
		}
		ext := filepath.Ext(clean)
		stem := strings.TrimSuffix(clean, ext)
		if stem == "" {
			stem = clean
			ext = ""
		}
		candidate := fmt.Sprintf("%s (%d)%s", stem, count+1, ext)
		for used[strings.ToLower(candidate)] > 0 {
			count++
			candidate = fmt.Sprintf("%s (%d)%s", stem, count+1, ext)
		}
		used[strings.ToLower(candidate)] = 1
		names[i] = candidate
	}
	return names
}

func (s *Service) activePasteAttachmentsLocked(paste *Paste) []Attachment {
	raw := s.attachmentsForPasteLocked(paste)
	items := make([]Attachment, 0, len(raw))
	for _, att := range raw {
		if att == nil || att.Status != "active" {
			continue
		}
		items = append(items, *att)
	}
	return items
}

func (s *Service) streamAttachmentsAsZip(ctx context.Context, attachments []Attachment) io.ReadCloser {
	pr, pw := io.Pipe()
	entryNames := uniqueZipEntryNames(attachments)
	go func() {
		zw := zip.NewWriter(pw)
		for i := range attachments {
			if ctx.Err() != nil {
				_ = zw.Close()
				_ = pw.CloseWithError(ctx.Err())
				return
			}
			att := attachments[i]
			stream, err := s.objectStream(ctx, &att)
			if err != nil {
				_ = zw.Close()
				_ = pw.CloseWithError(err)
				return
			}
			modified := att.CreatedAt.UTC()
			if modified.IsZero() {
				modified = time.Now().UTC()
			}
			header := &zip.FileHeader{
				Name:     entryNames[i],
				Method:   zipMethodForFileName(entryNames[i]),
				Modified: modified,
			}
			header.SetMode(0o644)
			entryWriter, err := zw.CreateHeader(header)
			if err != nil {
				_ = stream.Body.Close()
				_ = zw.Close()
				_ = pw.CloseWithError(err)
				return
			}
			_, copyErr := io.Copy(entryWriter, stream.Body)
			_ = stream.Body.Close()
			if copyErr != nil {
				_ = zw.Close()
				_ = pw.CloseWithError(copyErr)
				return
			}
		}
		if err := zw.Close(); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()
	return pr
}

func (s *Service) OpenPasteArchiveWithContext(ctx context.Context, userID string, pasteID string) (ArchiveDownload, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	paste, err := s.ownerPasteLocked(ctx, userID, pasteID)
	if err != nil {
		s.mu.Unlock()
		return ArchiveDownload{}, err
	}
	snapshots := s.activePasteAttachmentsLocked(paste)
	if len(snapshots) == 0 {
		s.mu.Unlock()
		return ArchiveDownload{}, E(http.StatusNotFound, "attachment_not_found", "paste has no active attachments")
	}
	for _, att := range snapshots {
		if att.ScanStatus == "malicious" {
			s.mu.Unlock()
			return ArchiveDownload{}, E(http.StatusForbidden, "malicious_file", "file is blocked")
		}
	}
	archiveName := safeArchiveBaseName(paste.Title, paste.ID)
	atomicStore, hasAtomic := s.content.Attachments.(AtomicAttachmentDownloadStore)
	if !hasAtomic {
		for _, snap := range snapshots {
			if live, lookupErr := s.attachmentByIDLocked(ctx, snap.ID); lookupErr == nil && live != nil {
				live.DownloadN++
				_ = s.updateAttachmentLocked(ctx, live)
			}
		}
	}
	s.mu.Unlock()

	if hasAtomic {
		for _, snap := range snapshots {
			if updated, incErr := atomicStore.IncrementAttachmentDownload(ctx, snap.ID); incErr == nil {
				s.mu.Lock()
				_ = s.cacheAttachmentLocked(updated)
				s.mu.Unlock()
			}
		}
	}

	return ArchiveDownload{
		FileName: archiveName,
		Body:     s.streamAttachmentsAsZip(ctx, snapshots),
	}, nil
}

func (s *Service) OpenSharedPasteArchiveWithClaimOrAccessGrantContext(ctx context.Context, token string, claimToken string, accessGranted bool, viewerUserID string) (ArchiveDownload, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	if err := s.refuseDestroyedByTokenLocked(ctx, token); err != nil {
		s.mu.Unlock()
		return ArchiveDownload{}, err
	}
	share, paste, err := s.validShareAccessLocked(ctx, token, "", viewerUserID, false, true)
	if err != nil {
		s.mu.Unlock()
		return ArchiveDownload{}, err
	}
	transfer, err := s.transferForShareLocked(ctx, share.ID)
	if err != nil {
		s.mu.Unlock()
		return ArchiveDownload{}, err
	}
	if transfer != nil {
		if _, _, _, err := s.validTransferClaimLocked(ctx, token, claimToken, viewerUserID); err != nil {
			s.mu.Unlock()
			return ArchiveDownload{}, err
		}
	} else if !accessGranted {
		s.mu.Unlock()
		return ArchiveDownload{}, E(http.StatusUnauthorized, "share_access_required", "open this share before downloading attachments")
	}

	snapshots := s.activePasteAttachmentsLocked(paste)
	if len(snapshots) == 0 {
		s.mu.Unlock()
		return ArchiveDownload{}, E(http.StatusNotFound, "attachment_not_found", "share has no active attachments")
	}
	var totalBytes int64
	for _, att := range snapshots {
		if att.ScanStatus != "clean" {
			s.mu.Unlock()
			return ArchiveDownload{}, E(http.StatusForbidden, "scan_not_clean", "public downloads require clean scan status")
		}
		totalBytes += att.Size
	}

	owner := s.usersByID[share.UserID]
	plan, _ := s.planForUserLocked(owner)
	archiveName := safeArchiveBaseName(paste.Title, share.Token)
	atomicStore, atomic := s.content.Shares.(AtomicShareStore)
	if atomic {
		shareID := share.ID
		ownerID := share.UserID
		now := s.now().UTC()
		s.mu.Unlock()

		rangedAtomic, hasRanged := atomicStore.(RangedAtomicShareStore)
		if hasRanged {
			consumed, updatedFirst, consumeErr := rangedAtomic.ConsumeShareDownloadSlice(ctx, shareID, snapshots[0].ID, ownerID, totalBytes, true, plan.DailyShareDownloadBytes, now)
			if consumeErr != nil {
				return ArchiveDownload{}, consumeErr
			}
			s.mu.Lock()
			_ = s.cacheShareLocked(consumed)
			_ = s.cacheAttachmentLocked(updatedFirst)
			s.mu.Unlock()
			if attAtomic, ok := s.content.Attachments.(AtomicAttachmentDownloadStore); ok {
				for _, extra := range snapshots[1:] {
					if updatedAtt, incErr := attAtomic.IncrementAttachmentDownload(ctx, extra.ID); incErr == nil {
						s.mu.Lock()
						_ = s.cacheAttachmentLocked(updatedAtt)
						s.mu.Unlock()
					}
				}
			}
		} else {
			consumed, updatedFirst, consumeErr := atomicStore.ConsumeShareDownload(ctx, shareID, snapshots[0].ID, ownerID, plan.DailyShareDownloadBytes, now)
			if consumeErr != nil {
				return ArchiveDownload{}, consumeErr
			}
			s.mu.Lock()
			_ = s.cacheShareLocked(consumed)
			_ = s.cacheAttachmentLocked(updatedFirst)
			s.mu.Unlock()
		}

		rawZip := s.streamAttachmentsAsZip(ctx, snapshots)
		s.mu.Lock()
		wrappedBody := s.sharedDownloadBody(ctx, transfer, token, claimToken, viewerUserID, rawZip)
		s.mu.Unlock()
		return ArchiveDownload{
			FileName: archiveName,
			Body:     wrappedBody,
		}, nil
	}

	if share.MaxDownloads > 0 && share.DownloadCount >= share.MaxDownloads {
		s.mu.Unlock()
		return ArchiveDownload{}, E(http.StatusGone, "download_limit_reached", "share download limit reached")
	}
	downloadBytes, err := s.dailyMetricLocked(ctx, share.UserID, "share_download")
	if err != nil {
		s.mu.Unlock()
		return ArchiveDownload{}, err
	}
	if downloadBytes+totalBytes > plan.DailyShareDownloadBytes {
		s.mu.Unlock()
		return ArchiveDownload{}, E(http.StatusForbidden, "daily_download_limit", "daily share download traffic exceeds plan limit")
	}
	firstLive, err := s.attachmentByIDLocked(ctx, snapshots[0].ID)
	if err != nil || firstLive == nil {
		s.mu.Unlock()
		return ArchiveDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment content is unavailable")
	}
	now := s.now().UTC()
	if err := s.commitSharedDownloadSliceLocked(ctx, share, firstLive, totalBytes, true, now); err != nil {
		s.mu.Unlock()
		return ArchiveDownload{}, err
	}
	for _, extra := range snapshots[1:] {
		if live, lookupErr := s.attachmentByIDLocked(ctx, extra.ID); lookupErr == nil && live != nil {
			live.DownloadN++
			_ = s.updateAttachmentLocked(ctx, live)
		}
	}
	rawZip := s.streamAttachmentsAsZip(ctx, snapshots)
	wrappedBody := s.sharedDownloadBody(ctx, transfer, token, claimToken, viewerUserID, rawZip)
	s.mu.Unlock()

	return ArchiveDownload{
		FileName: archiveName,
		Body:     wrappedBody,
	}, nil
}
