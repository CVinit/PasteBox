package app

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// BusinessTransactionStore owns cross-repository mutations that must commit as
// one database transaction in production.
type BusinessTransactionStore interface {
	RedeemCode(ctx context.Context, input RedemptionTransactionInput) (RedemptionTransactionResult, error)
	ApplyBilling(ctx context.Context, input BillingTransactionInput) (BillingTransactionResult, error)
}

// AuthRegistrationTransactionStore commits newly registered users together
// with their durable authentication records and welcome mail. Production
// stores implement this with one PostgreSQL transaction; the service keeps
// its existing in-memory fallback for tests and local development.
type AuthRegistrationTransactionStore interface {
	RegisterUser(ctx context.Context, user User, mail Mail) error
	RegisterUserWithEmailVerification(ctx context.Context, user User, mail Mail, tokenHash string, email string, usedAt time.Time) error
	RegisterOAuthUser(ctx context.Context, input OAuthRegistrationTransactionInput) error
}

type OAuthRegistrationTransactionInput struct {
	User     User
	Identity OAuthIdentity
	Audits   []AuditLog
	Mail     Mail
}

type PasteDailyMetricTransactionStore interface {
	CreatePasteWithDailyMetric(ctx context.Context, paste Paste, day time.Time, bytes int64) error
	UpdatePasteWithDailyMetric(ctx context.Context, paste Paste, day time.Time, bytes int64) error
}

type PasswordResetTransactionStore interface {
	FinishPasswordReset(ctx context.Context, input PasswordResetTransactionInput) (PasswordResetTransactionResult, error)
}

type PasswordResetTransactionInput struct {
	TokenHash     string
	PasswordHash  string
	UsedAt        time.Time
	MailID        string
	MailCreatedAt time.Time
}

type PasswordResetTransactionResult struct {
	User User
	Mail Mail
}

type RedemptionTransactionInput struct {
	UserID     string
	CodeHash   string
	RecordID   string
	AuditID    string
	RedeemedAt time.Time
}

type RedemptionTransactionResult struct {
	User   User
	Batch  RedemptionBatch
	Code   RedemptionCode
	Record RedemptionRecord
	Audit  AuditLog
}

type BillingTransactionInput struct {
	ActorID             string
	OrderID             string
	TxID                string
	DesiredStatus       string
	RevokePlan          bool
	RequirePaymentMatch bool
	EventID             string
	EventProvider       string
	EventType           string
	IdempotencyKey      string
	Metadata            map[string]any
	AuditID             string
	MailID              string
	OccurredAt          time.Time
}

type BillingTransactionResult struct {
	User          *User
	Order         *Order
	Event         *WebhookEvent
	Audit         *AuditLog
	Mail          *Mail
	ExistingEvent bool
}

func BuildRedemptionTransaction(
	input RedemptionTransactionInput,
	user User,
	batch RedemptionBatch,
	code RedemptionCode,
	userRedemptions int,
) (RedemptionTransactionResult, error) {
	now := input.RedeemedAt.UTC()
	if err := ValidateRedemption(user, batch, code, userRedemptions, now); err != nil {
		return RedemptionTransactionResult{}, err
	}

	code = cloneRedemptionCode(code, true)
	batch = cloneRedemptionBatch(batch)
	code.RedeemedBy = user.ID
	code.RedeemedAt = &now
	batch.RedeemedCount++
	batch.UpdatedAt = now
	record := RedemptionRecord{
		ID:        input.RecordID,
		CodeHash:  code.CodeHash,
		BatchID:   batch.ID,
		UserID:    user.ID,
		PlanID:    batch.PlanID,
		CreatedAt: now,
	}
	user.PlanID = batch.PlanID
	expires := now.Add(time.Duration(batch.DurationDays) * 24 * time.Hour)
	if user.PlanExpiresAt != nil && user.PlanExpiresAt.After(now) {
		expires = user.PlanExpiresAt.Add(time.Duration(batch.DurationDays) * 24 * time.Hour)
	}
	user.PlanExpiresAt = &expires
	user.UpdatedAt = now
	audit := AuditLog{
		ID:        input.AuditID,
		ActorID:   user.ID,
		Action:    "billing.redemption_redeemed",
		Target:    batch.ID,
		Metadata:  map[string]any{"planId": batch.PlanID, "durationDays": batch.DurationDays},
		CreatedAt: now,
	}
	return RedemptionTransactionResult{User: user, Batch: batch, Code: code, Record: record, Audit: audit}, nil
}

// ValidateRedemption is shared by the in-memory path and the PostgreSQL
// transaction after it has locked the code, batch, and user rows.
func ValidateRedemption(user User, batch RedemptionBatch, code RedemptionCode, userRedemptions int, now time.Time) error {
	if user.DeletedAt != nil {
		return E(http.StatusUnauthorized, "user_not_found", "user not found")
	}
	if user.Frozen {
		return E(http.StatusForbidden, "account_frozen", "account is frozen")
	}
	if batch.Disabled {
		return E(http.StatusForbidden, "redemption_batch_disabled", "redemption batch is disabled")
	}
	if batch.ExpiresAt != nil && !batch.ExpiresAt.After(now) {
		return E(http.StatusGone, "redemption_batch_expired", "redemption batch is expired")
	}
	if code.RedeemedAt != nil || code.RedeemedBy != "" {
		return E(http.StatusConflict, "redemption_code_used", "redemption code has already been used")
	}
	if batch.RedeemedCount >= batch.MaxTotalRedemptions {
		return E(http.StatusConflict, "redemption_batch_limit", "redemption batch redemption limit reached")
	}
	if len(batch.AllowedEmails) > 0 && !contains(batch.AllowedEmails, normalizeEmail(user.Email)) {
		return E(http.StatusForbidden, "redemption_email_not_allowed", "redemption code is not valid for this email")
	}
	if len(batch.AllowedDomains) > 0 && !contains(batch.AllowedDomains, emailDomain(user.Email)) {
		return E(http.StatusForbidden, "redemption_domain_not_allowed", "redemption code is not valid for this email domain")
	}
	if userRedemptions >= batch.MaxRedemptionsPerUser {
		return E(http.StatusConflict, "redemption_user_limit", "user redemption limit reached")
	}
	return nil
}

// BuildBillingTransaction applies billing rules to detached values. Callers
// publish the result to caches only after persistence commits.
func BuildBillingTransaction(input BillingTransactionInput, order *Order, user *User) (BillingTransactionResult, error) {
	now := input.OccurredAt.UTC()
	status := strings.ToLower(strings.TrimSpace(input.DesiredStatus))
	result := BillingTransactionResult{}
	if order != nil {
		clonedOrder := *order
		result.Order = &clonedOrder
	}

	if input.EventID != "" && input.IdempotencyKey != "" {
		provider := normalizeProvider(input.EventProvider)
		if provider == "" && result.Order != nil {
			provider = result.Order.Provider
		}
		provider = defaultString(provider, "local")
		eventType := strings.TrimSpace(input.EventType)
		if eventType == "" && status == "paid" {
			eventType = "payment.succeeded"
		}
		event := WebhookEvent{
			ID:             input.EventID,
			Provider:       provider,
			EventType:      eventType,
			TargetID:       strings.TrimSpace(input.OrderID),
			IdempotencyKey: strings.TrimSpace(input.IdempotencyKey),
			Processed:      true,
			Metadata:       cloneMetadata(input.Metadata),
			ReceivedAt:     now,
		}
		if txID := strings.TrimSpace(input.TxID); txID != "" {
			event.Metadata["txId"] = txID
		}
		result.Event = &event
	}

	if status == "" {
		return result, nil
	}
	if result.Order == nil {
		if status == "paid" {
			return BillingTransactionResult{}, E(http.StatusNotFound, "order_not_found", "order not found")
		}
		return result, nil
	}

	previousStatus := result.Order.Status
	if status == "paid" {
		if previousStatus == "paid" {
			if result.Event != nil && result.Order.TxID != "" {
				result.Event.Metadata["txId"] = result.Order.TxID
			}
			return result, nil
		}
		if user == nil {
			return BillingTransactionResult{}, E(http.StatusNotFound, "user_not_found", "user not found")
		}
		if err := validatePaidOrderWebhookMetadata(*result.Order, input.ActorID, input.Metadata, input.RequirePaymentMatch); err != nil {
			return BillingTransactionResult{}, err
		}
		previousPlanID := user.PlanID
		clonedUser := *user
		result.User = &clonedUser
		result.Order.Status = "paid"
		result.Order.TxID = strings.TrimSpace(input.TxID)
		result.Order.PaidAt = &now
		result.User.PlanID = result.Order.PlanID
		days := 30
		if result.Order.Period == "yearly" {
			days = 365
		}
		expires := now.Add(time.Duration(days) * 24 * time.Hour)
		if previousPlanID == result.Order.PlanID && user.PlanExpiresAt != nil && user.PlanExpiresAt.After(now) {
			expires = user.PlanExpiresAt.UTC().Add(time.Duration(days) * 24 * time.Hour)
		}
		result.User.PlanExpiresAt = &expires
		result.User.UpdatedAt = now
		auditMetadata := cloneMetadata(input.Metadata)
		auditMetadata["planId"] = result.Order.PlanID
		auditMetadata["provider"] = result.Order.Provider
		if result.Order.TxID != "" {
			auditMetadata["txId"] = result.Order.TxID
		}
		result.Audit = &AuditLog{ID: input.AuditID, ActorID: input.ActorID, Action: "billing.order_paid", Target: result.Order.ID, Metadata: auditMetadata, CreatedAt: now}
		result.Mail = &Mail{ID: input.MailID, To: result.User.Email, Subject: "PasteBox payment received", Body: "Your membership is active.", CreatedAt: now}
		return result, nil
	}

	if previousStatus == status || (previousStatus == "paid" && !input.RevokePlan) {
		return result, nil
	}
	planRevoked := false
	if input.RevokePlan && previousStatus == "paid" {
		if user == nil {
			return BillingTransactionResult{}, E(http.StatusNotFound, "user_not_found", "user not found")
		}
		if user.PlanID == result.Order.PlanID {
			clonedUser := *user
			clonedUser.PlanID = "free"
			clonedUser.PlanExpiresAt = nil
			clonedUser.UpdatedAt = now
			result.User = &clonedUser
			planRevoked = true
		}
	}
	result.Order.Status = status
	auditMetadata := cloneMetadata(input.Metadata)
	auditMetadata["planId"] = result.Order.PlanID
	auditMetadata["provider"] = result.Order.Provider
	auditMetadata["previousStatus"] = previousStatus
	auditMetadata["planRevoked"] = planRevoked
	result.Audit = &AuditLog{ID: input.AuditID, ActorID: input.ActorID, Action: "billing.order_" + status, Target: result.Order.ID, Metadata: auditMetadata, CreatedAt: now}
	return result, nil
}

// OAuthAccountTransactionStore links an existing account and records its audit
// entries in the same commit as the verified profile update.
type OAuthAccountTransactionStore interface {
	SaveOAuthAccount(context.Context, User, *OAuthIdentity, []AuditLog) error
}

func validatePaidOrderWebhookMetadata(order Order, actorID string, metadata map[string]any, requireMatch bool) error {
	if !strings.HasPrefix(strings.TrimSpace(actorID), "webhook:") {
		return nil
	}
	if manual, _ := metadata["manual"].(bool); manual {
		return nil
	}
	switch normalizeProvider(order.Provider) {
	case "stripe":
		stripeObj, hasObj := metadata["stripeObject"].(map[string]any)
		if !hasObj || stripeObj == nil {
			if requireMatch {
				return E(http.StatusBadRequest, "payment_amount_mismatch", "Stripe payment object is missing")
			}
			return nil
		}
		if ps := strings.ToLower(strings.TrimSpace(anyMetadataString(stripeObj["payment_status"]))); ps != "" && ps != "paid" && ps != "no_payment_required" {
			return E(http.StatusBadRequest, "payment_not_completed", "Stripe payment is not completed")
		}
		currency := strings.ToUpper(strings.TrimSpace(anyMetadataString(stripeObj["currency"])))
		if currency == "" {
			if requireMatch {
				return E(http.StatusBadRequest, "payment_currency_mismatch", "Stripe payment currency is missing")
			}
		} else if !strings.EqualFold(currency, strings.TrimSpace(order.Currency)) {
			return E(http.StatusBadRequest, "payment_currency_mismatch", "Stripe payment currency does not match order")
		}
		paidCents, hasAmount, err := firstMetadataInt64(stripeObj, "amount_total", "amount_paid", "amount")
		if err != nil {
			return E(http.StatusBadRequest, "payment_amount_mismatch", "Stripe payment amount is invalid")
		}
		if !hasAmount {
			if requireMatch {
				return E(http.StatusBadRequest, "payment_amount_mismatch", "Stripe payment amount is missing")
			}
			return nil
		}
		if paidCents < order.AmountCents {
			return E(http.StatusBadRequest, "payment_amount_mismatch", "Stripe payment amount is less than order total")
		}
	case "epusdt":
		if amount, hasAmount, err := metadataFloat64(metadata, "amount"); err != nil {
			return E(http.StatusBadRequest, "payment_amount_mismatch", "Epusdt order amount is invalid")
		} else if hasAmount && amount <= 0 {
			return E(http.StatusBadRequest, "payment_amount_mismatch", "Epusdt order amount must be positive")
		}
		actual, hasActual, err := metadataFloat64(metadata, "actualAmount")
		if err != nil {
			return E(http.StatusBadRequest, "payment_amount_mismatch", "Epusdt actual payment amount is invalid")
		}
		if !hasActual {
			if requireMatch {
				return E(http.StatusBadRequest, "payment_amount_mismatch", "Epusdt actual payment amount is missing")
			}
			return nil
		}
		if actual <= 0 {
			return E(http.StatusBadRequest, "payment_amount_mismatch", "Epusdt actual payment amount must be positive")
		}
		orderCurrency := strings.ToUpper(strings.TrimSpace(order.Currency))
		if orderCurrency == "USD" || orderCurrency == "USDT" {
			expected := float64(order.AmountCents) / 100.0
			if actual+0.05 < expected {
				return E(http.StatusBadRequest, "payment_amount_mismatch", "Epusdt actual payment amount is less than order total")
			}
		}
	}
	return nil
}

func anyMetadataString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	default:
		return fmt.Sprint(typed)
	}
}

func firstMetadataInt64(values map[string]any, keys ...string) (int64, bool, error) {
	for _, key := range keys {
		raw, ok := values[key]
		if !ok || raw == nil {
			continue
		}
		str := strings.TrimSpace(anyMetadataString(raw))
		if str == "" {
			continue
		}
		switch typed := raw.(type) {
		case int64:
			return typed, true, nil
		case int:
			return int64(typed), true, nil
		case float64:
			if math.IsNaN(typed) || math.IsInf(typed, 0) || math.Trunc(typed) != typed {
				return 0, true, fmt.Errorf("non-integer amount")
			}
			return int64(typed), true, nil
		case json.Number:
			parsed, err := typed.Int64()
			if err != nil {
				return 0, true, err
			}
			return parsed, true, nil
		default:
			parsed, err := strconv.ParseInt(str, 10, 64)
			if err != nil {
				return 0, true, err
			}
			return parsed, true, nil
		}
	}
	return 0, false, nil
}

func metadataFloat64(values map[string]any, key string) (float64, bool, error) {
	if values == nil {
		return 0, false, nil
	}
	raw, ok := values[key]
	if !ok || raw == nil {
		return 0, false, nil
	}
	str := strings.TrimSpace(anyMetadataString(raw))
	if str == "" {
		return 0, false, nil
	}
	parsed, err := strconv.ParseFloat(str, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, true, fmt.Errorf("invalid decimal amount")
	}
	return parsed, true, nil
}
