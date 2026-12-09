package httpserver

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"pastebox/internal/app"
)

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	payload, err := s.app.AdminDashboardWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) adminSEOTraffic(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	s.flushSEOTraffic(r.Context())
	summary, err := s.app.AdminSEOTrafficWithContext(r.Context(), user.ID, seoIndexedURLCount())
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) adminRuntimeConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cfg, err := s.app.AdminRuntimeConfigWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminUpdateRuntimeConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.RuntimeConfigPatch
	if !s.decode(w, r, &req) {
		return
	}
	cfg, err := s.app.AdminUpdateRuntimeConfigWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("runtime config updated", "actor_id", user.ID, "log_level", cfg.LogLevel, "guest_uploads_enabled", cfg.GuestUploads.Enabled, "rate_limits_enabled", cfg.RateLimits.Enabled, "alerts_enabled", cfg.Alerts.Enabled)
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminManagedConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cfg, err := s.app.AdminManagedConfigWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminUpdateManagedConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.ManagedConfigUpdate
	if !s.decode(w, r, &req) {
		return
	}
	cfg, err := s.app.AdminUpdateManagedConfigWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Info("managed application config updated", "actor_id", user.ID, "public_url", cfg.Config.Site.PublicURL)
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminRuntimePanel(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	panel, err := s.app.AdminRuntimePanelWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, panel)
}

func (s *Server) adminManualWorkItems(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.app.AdminManualWorkItemsWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) adminUpdateCatalog(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.AdminPlanUpdate
	if !s.decode(w, r, &req) {
		return
	}
	catalog, err := s.app.AdminUpdateCatalogWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, catalog)
}

func (s *Server) adminUpdateCatalogEntries(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.AdminPlanUpdate
	if !s.decode(w, r, &req) {
		return
	}
	catalog, err := s.app.AdminUpdateCatalogEntries(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, catalog)
}

func (s *Server) adminProviderTest(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cfg, err := s.app.AdminProviderTestWithContext(r.Context(), user.ID, chi.URLParam(r, "provider"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminRedemptionBatches(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	batches, err := s.app.AdminListRedemptionBatchesWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"batches": batches})
}

func (s *Server) adminCreateRedemptionBatch(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		PlanID                string     `json:"planId"`
		DurationDays          int        `json:"durationDays"`
		Quantity              int        `json:"quantity"`
		ExpiresAt             *time.Time `json:"expiresAt"`
		MaxTotalRedemptions   int        `json:"maxTotalRedemptions"`
		MaxRedemptionsPerUser int        `json:"maxRedemptionsPerUser"`
		AllowedEmails         []string   `json:"allowedEmails"`
		AllowedDomains        []string   `json:"allowedDomains"`
		Note                  string     `json:"note"`
		Disabled              bool       `json:"disabled"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	batch, err := s.app.AdminCreateRedemptionBatchWithContext(r.Context(), user.ID, app.RedemptionBatchInput{
		PlanID:                req.PlanID,
		DurationDays:          req.DurationDays,
		Quantity:              req.Quantity,
		ExpiresAt:             req.ExpiresAt,
		MaxTotalRedemptions:   req.MaxTotalRedemptions,
		MaxRedemptionsPerUser: req.MaxRedemptionsPerUser,
		AllowedEmails:         req.AllowedEmails,
		AllowedDomains:        req.AllowedDomains,
		Note:                  req.Note,
		Disabled:              req.Disabled,
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, batch)
}

func (s *Server) adminUpdateRedemptionBatch(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Disabled bool   `json:"disabled"`
		Note     string `json:"note"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	batch, err := s.app.AdminUpdateRedemptionBatchWithContext(r.Context(), user.ID, chi.URLParam(r, "batchID"), req.Disabled, req.Note)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, batch)
}

func (s *Server) adminAlertEvents(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	events, err := s.app.AdminAlertEventsWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts": events})
}

func (s *Server) adminSendTestAlert(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	event, err := s.app.AdminSendTestAlertWithContext(r.Context(), user.ID, req.Message)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	users, err := s.app.AdminUsersWithContext(r.Context(), user.ID, app.ListOptions{
		Query:  r.URL.Query().Get("query"),
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) adminSetUserPlan(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		PlanID    string     `json:"planId"`
		ExpiresAt *time.Time `json:"expiresAt"`
		Reason    string     `json:"reason"`
		TicketID  string     `json:"ticketId"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.AdminSetUserPlanWithContext(r.Context(), user.ID, chi.URLParam(r, "userID"), req.PlanID, req.ExpiresAt, req.Reason, req.TicketID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) adminFreezeUser(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Frozen bool `json:"frozen"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.AdminFreezeUserWithContext(r.Context(), user.ID, chi.URLParam(r, "userID"), req.Frozen)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) adminPastes(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	pastes, err := s.app.AdminPastesWithContext(r.Context(), user.ID, app.ListOptions{
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pastes": pastes})
}

func (s *Server) adminTakedownPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.AdminTakedownPasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "taken_down"})
}

func (s *Server) adminAttachments(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	attachments, err := s.app.AdminAttachmentsWithContext(r.Context(), user.ID, app.ListOptions{
		Query:  r.URL.Query().Get("query"),
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"attachments": attachments})
}

func (s *Server) adminFreezeAttachment(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Frozen bool `json:"frozen"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	attachment, err := s.app.AdminFreezeAttachmentWithContext(r.Context(), user.ID, chi.URLParam(r, "attachmentID"), req.Frozen)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, attachment)
}

func (s *Server) adminRetryScan(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	attachment, err := s.app.AdminRetryScanWithContext(r.Context(), user.ID, chi.URLParam(r, "attachmentID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, attachment)
}

func (s *Server) adminShares(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	shares, err := s.app.AdminSharesWithContext(r.Context(), user.ID, app.ListOptions{
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shares": shares})
}

func (s *Server) adminRevokeShare(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	share, err := s.app.AdminRevokeShareWithContext(r.Context(), user.ID, chi.URLParam(r, "shareID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, share)
}

func (s *Server) adminOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	orders, err := s.app.AdminOrdersPage(r.Context(), user.ID, app.ListOptions{Limit: parseListQueryInt(r.URL.Query().Get("limit")), Offset: parseListQueryInt(r.URL.Query().Get("offset"))})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders})
}

func (s *Server) adminWebhookEvents(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	events, err := s.app.AdminWebhookEventsPage(r.Context(), user.ID, app.ListOptions{Limit: parseListQueryInt(r.URL.Query().Get("limit")), Offset: parseListQueryInt(r.URL.Query().Get("offset"))})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"webhookEvents": events})
}

func (s *Server) adminReplayWebhookEvent(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	event, err := s.app.ReplayWebhookEventWithContext(r.Context(), user.ID, chi.URLParam(r, "eventID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (s *Server) adminAuditLogs(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	logs, err := s.app.AdminAuditLogsWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"auditLogs": logs})
}

func (s *Server) adminQueues(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	queues, err := s.app.AdminQueuesWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, queues)
}

func (s *Server) adminResolveReport(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	report, err := s.app.AdminResolveReportWithContext(r.Context(), user.ID, chi.URLParam(r, "reportID"), req.Status)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) adminRunCleanup(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	result, err := s.app.RunCleanupWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) adminRunBillingReconciliation(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	result, err := s.app.RunBillingReconciliationWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) adminMarkOrderPaid(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		TxID   string `json:"txId"`
		Reason string `json:"reason"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	order, err := s.app.MarkOrderPaidWithContext(r.Context(), user.ID, chi.URLParam(r, "orderID"), req.TxID, req.Reason)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, order)
}
