package httpserver

import (
	"net/http"

	"pastebox/internal/app"
	"pastebox/internal/plans"
)

type PublicSupportContacts struct {
	SupportEmail string `json:"supportEmail"`
	AbuseEmail   string `json:"abuseEmail"`
}

type PublicPlanCatalog struct {
	PricingVisible bool                   `json:"pricingVisible"`
	Plans          []plans.Plan           `json:"plans"`
	Prices         []app.BillingPrice     `json:"prices"`
	GuestUploads   app.GuestUploadConfig  `json:"guestUploads"`
	Registration   app.RegistrationConfig `json:"registration"`
	Transfers      PublicTransferConfig   `json:"transfers"`
}

// PublicTransferConfig publishes the bounds a send form has to respect, so the
// client derives them from the server instead of copying the numbers.
type PublicTransferConfig struct {
	MaxClaimQuota int `json:"maxClaimQuota"`
}

func (s *Server) planCatalog(w http.ResponseWriter, _ *http.Request) {
	catalog := s.app.Prices()
	writeJSON(w, http.StatusOK, PublicPlanCatalog{
		Plans:          catalog.Plans,
		Prices:         catalog.Prices,
		PricingVisible: catalog.PricingVisible,
		GuestUploads:   s.app.PublicGuestUploadsConfig(),
		Registration:   s.app.PublicRegistrationConfig(),
		Transfers:      PublicTransferConfig{MaxClaimQuota: app.MaxTransferClaimQuota},
	})
}

func (s *Server) supportContacts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, PublicSupportContacts{
		SupportEmail: s.currentConfig().SupportEmail,
		AbuseEmail:   s.currentConfig().AbuseEmail,
	})
}

func (s *Server) prices(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Prices())
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
		PlanID   string `json:"planId"`
		Period   string `json:"period"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	order, err := s.app.CreateOrderWithContext(r.Context(), user.ID, req.Provider, req.PlanID, req.Period)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	orders, err := s.app.ListOrdersWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders})
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target string `json:"target"`
		Reason string `json:"reason"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	reporterID := s.optionalUserID(r)
	report, err := s.app.ReportWithContext(r.Context(), reporterID, req.Target, req.Reason)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, report)
}
