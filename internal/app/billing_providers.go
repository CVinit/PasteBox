package app

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"pastebox/internal/config"
	"pastebox/internal/plans"
)

type livePaymentCheckout struct {
	CheckoutURL  string
	Address      string
	Chain        string
	ProviderData map[string]any
}

func useLiveStripeAPI(cfg config.Config) bool {
	return strings.TrimSpace(cfg.Stripe.SecretKey) != ""
}

func useLiveEpusdtAPI(cfg config.Config) bool {
	return strings.TrimSpace(cfg.Epusdt.APIBaseURL) != "" && strings.TrimSpace(cfg.Epusdt.SecretKey) != ""
}

func createStripeCheckoutSession(ctx context.Context, cfg config.Config, orderID string, userEmail string, planID string, period string, price plans.Price) (livePaymentCheckout, error) {
	if cfg.AppEnv == "production" && !cfg.StripeEnabled {
		return livePaymentCheckout{}, E(http.StatusServiceUnavailable, "payment_provider_not_configured", "Stripe is not enabled")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.Stripe.APIBaseURL), "/")
	if baseURL == "" {
		baseURL = config.DefaultStripeAPIBaseURL
	}
	parsedBase, err := url.Parse(baseURL)
	if err != nil || parsedBase.Scheme == "" || parsedBase.Host == "" {
		return livePaymentCheckout{}, E(http.StatusServiceUnavailable, "payment_provider_not_configured", "Stripe API base URL is invalid")
	}
	if cfg.AppEnv == "production" && (parsedBase.Scheme != "https" || isLocalHost(parsedBase.Hostname())) {
		return livePaymentCheckout{}, E(http.StatusServiceUnavailable, "payment_provider_not_configured", "production Stripe API base URL must use HTTPS on a real host")
	}

	publicURL := strings.TrimRight(strings.TrimSpace(cfg.PublicURL), "/")
	successURL := publicURL + "/app/billing?orderId=" + url.QueryEscape(orderID)
	cancelURL := publicURL + "/app/billing?orderId=" + url.QueryEscape(orderID) + "&status=cancelled"

	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("client_reference_id", orderID)
	form.Set("success_url", successURL)
	form.Set("cancel_url", cancelURL)
	if strings.TrimSpace(userEmail) != "" {
		form.Set("customer_email", strings.TrimSpace(userEmail))
	}
	form.Set("metadata[order_id]", orderID)
	form.Set("metadata[plan_id]", planID)
	form.Set("metadata[period]", period)
	form.Set("line_items[0][quantity]", "1")
	form.Set("line_items[0][price_data][currency]", strings.ToLower(strings.TrimSpace(price.Currency)))
	form.Set("line_items[0][price_data][unit_amount]", strconv.FormatInt(price.AmountCents, 10))
	form.Set("line_items[0][price_data][product_data][name]", fmt.Sprintf("PasteBox %s (%s)", strings.ToUpper(planID), period))

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, baseURL+"/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "could not prepare Stripe checkout request")
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.Stripe.SecretKey))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", "pastebox-order-"+orderID)

	resp, err := newSensitiveHTTPClient(10 * time.Second).Do(req)
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Stripe checkout session request failed")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "could not read Stripe checkout session response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Stripe rejected checkout session creation")
	}

	var parsed struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || strings.TrimSpace(parsed.URL) == "" {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Stripe checkout session did not return a redirect URL")
	}
	sessionURL, err := url.Parse(strings.TrimSpace(parsed.URL))
	if err != nil || sessionURL.Scheme == "" || sessionURL.Host == "" {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Stripe returned an invalid checkout URL")
	}
	if cfg.AppEnv == "production" && (sessionURL.Scheme != "https" || isLocalHost(sessionURL.Hostname())) {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "production Stripe checkout URL must use HTTPS")
	}

	return livePaymentCheckout{
		CheckoutURL: sessionURL.String(),
		ProviderData: map[string]any{
			"planId":    planID,
			"period":    period,
			"sessionId": parsed.ID,
			"mode":      "live_api",
		},
	}, nil
}

func signEpusdtParams(params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for key, val := range params {
		if key == "signature" || strings.TrimSpace(val) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+strings.TrimSpace(params[key]))
	}
	sum := md5.Sum([]byte(strings.Join(parts, "&") + strings.TrimSpace(secret)))
	return hex.EncodeToString(sum[:])
}

func createEpusdtTransaction(ctx context.Context, cfg config.Config, orderID string, planID string, period string, price plans.Price) (livePaymentCheckout, error) {
	if cfg.AppEnv == "production" && !cfg.EpusdtEnabled {
		return livePaymentCheckout{}, E(http.StatusServiceUnavailable, "payment_provider_not_configured", "Epusdt is not enabled")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.Epusdt.APIBaseURL), "/")
	parsedBase, err := url.Parse(baseURL)
	if err != nil || parsedBase.Scheme == "" || parsedBase.Host == "" {
		return livePaymentCheckout{}, E(http.StatusServiceUnavailable, "payment_provider_not_configured", "Epusdt API base URL is invalid")
	}
	if cfg.AppEnv == "production" && (parsedBase.Scheme != "https" || isLocalHost(parsedBase.Hostname())) {
		return livePaymentCheckout{}, E(http.StatusServiceUnavailable, "payment_provider_not_configured", "production Epusdt API base URL must use HTTPS on a real host")
	}

	publicURL := strings.TrimRight(strings.TrimSpace(cfg.PublicURL), "/")
	notifyURL := publicURL + "/api/v1/billing/webhooks/epusdt"
	redirectURL := publicURL + "/app/billing?orderId=" + url.QueryEscape(orderID)
	amountFloat := float64(price.AmountCents) / 100.0
	amountText := strconv.FormatFloat(amountFloat, 'f', -1, 64)

	stringParams := map[string]string{
		"order_id":     orderID,
		"amount":       amountText,
		"notify_url":   notifyURL,
		"redirect_url": redirectURL,
	}
	signature := signEpusdtParams(stringParams, cfg.Epusdt.SecretKey)

	payload, err := json.Marshal(map[string]any{
		"order_id":     orderID,
		"amount":       amountFloat,
		"notify_url":   notifyURL,
		"redirect_url": redirectURL,
		"signature":    signature,
	})
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "could not encode Epusdt order request")
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, baseURL+"/api/v1/order/create-transaction", bytes.NewReader(payload))
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "could not prepare Epusdt order request")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := newSensitiveHTTPClient(10 * time.Second).Do(req)
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Epusdt transaction request failed")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "could not read Epusdt transaction response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Epusdt rejected transaction creation")
	}

	var parsed struct {
		StatusCode int    `json:"status_code"`
		Message    string `json:"message"`
		Data       struct {
			TradeID      string `json:"trade_id"`
			OrderID      string `json:"order_id"`
			ActualAmount any    `json:"actual_amount"`
			Token        string `json:"token"`
			PaymentURL   string `json:"payment_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "invalid Epusdt transaction response")
	}
	if parsed.StatusCode != 200 || strings.TrimSpace(parsed.Data.PaymentURL) == "" {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Epusdt did not return an active payment session")
	}
	paymentURL, err := url.Parse(strings.TrimSpace(parsed.Data.PaymentURL))
	if err != nil || paymentURL.Scheme == "" || paymentURL.Host == "" {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "Epusdt returned an invalid payment URL")
	}
	if cfg.AppEnv == "production" && (paymentURL.Scheme != "https" || isLocalHost(paymentURL.Hostname())) {
		return livePaymentCheckout{}, E(http.StatusBadGateway, "payment_provider_error", "production Epusdt payment URL must use HTTPS")
	}

	address := strings.TrimSpace(parsed.Data.Token)
	if address == "" {
		address = strings.TrimSpace(cfg.Epusdt.Address)
	}
	chain := strings.TrimSpace(cfg.Epusdt.Chain)
	if chain == "" {
		chain = "USDT-TRC20"
	}

	return livePaymentCheckout{
		CheckoutURL: paymentURL.String(),
		Address:     address,
		Chain:       chain,
		ProviderData: map[string]any{
			"planId":       planID,
			"period":       period,
			"tradeId":      parsed.Data.TradeID,
			"actualAmount": parsed.Data.ActualAmount,
			"mode":         "live_api",
		},
	}, nil
}
