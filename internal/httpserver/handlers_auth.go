package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"pastebox/internal/app"
)

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email                 string `json:"email"`
		Password              string `json:"password"`
		DisplayName           string `json:"displayName"`
		Language              string `json:"language"`
		EmailVerificationCode string `json:"emailVerificationCode"`
		TurnstileToken        string `json:"turnstileToken"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	result, err := s.app.Register(r.Context(), app.RegisterInput{
		Email:                 req.Email,
		Password:              req.Password,
		DisplayName:           req.DisplayName,
		Language:              req.Language,
		EmailVerificationCode: req.EmailVerificationCode,
		TurnstileToken:        req.TurnstileToken,
		RemoteIP:              s.clientIP(r),
	})
	if s.handleErr(w, err) {
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	s.logger.Debug("user registered", "user_id", result.User.ID, "plan_id", result.User.PlanID, "email_verified", result.User.EmailVerified)
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) startRegistrationEmailVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	resp, err := s.app.StartRegistrationEmailVerification(r.Context(), req.Email)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	result, err := s.app.LoginFromIP(r.Context(), req.Email, req.Password, s.clientIP(r))
	if s.handleErr(w, err) {
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	s.logger.Debug("user logged in", "user_id", result.User.ID, "plan_id", result.User.PlanID, "role", result.User.Role)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if s.handleErr(w, s.app.Logout(r.Context(), cookie.Value)) {
			return
		}
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) logoutAll(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.LogoutAll(r.Context(), user.ID)) {
		return
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) startEmailVerification(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	resp, err := s.app.StartEmailVerificationWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) finishEmailVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	user, err := s.app.FinishEmailVerificationWithContext(r.Context(), req.Token)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) startPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	resp, err := s.app.StartPasswordReset(r.Context(), req.Email)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) finishPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	err := s.app.FinishPasswordReset(r.Context(), req.Token, req.Password)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		DisplayName string `json:"displayName"`
		Language    string `json:"language"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.UpdateProfileWithContext(r.Context(), user.ID, req.DisplayName, req.Language)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) unlinkOAuthIdentity(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	updated, err := s.app.UnlinkOAuthIdentityWithContext(r.Context(), user.ID, chi.URLParam(r, "provider"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) requestAccountDeletion(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	updated, err := s.app.RequestAccountDeletionWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) cancelAccountDeletion(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	updated, err := s.app.CancelAccountDeletionWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) executeAccountDeletion(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	err := s.app.ExecuteAccountDeletionWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) exportMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	payload, err := s.app.ExportUserWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="pastebox-export.json"`)
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) quota(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	quota, err := s.app.QuotaWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, quota)
}

func (s *Server) redeemCode(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.RedeemCodeWithContext(r.Context(), user.ID, req.Code)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) listAPITokens(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	tokens, err := s.app.ListAPITokensWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": tokens})
}

func (s *Server) createAPIToken(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.APITokenInput
	if !s.decode(w, r, &req) {
		return
	}
	created, err := s.app.CreateAPITokenWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) revokeAPIToken(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.RevokeAPITokenWithContext(r.Context(), user.ID, chi.URLParam(r, "tokenID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}
