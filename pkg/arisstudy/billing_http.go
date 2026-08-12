package arisstudy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maximumStripeWebhookBody = 64 << 10

func (api httpAPI) billingForLearner(learnerID ID) (BillingStatusResponse, error) {
	if api.service.Billing == nil {
		return bypassBillingStatus(), nil
	}
	return api.service.Billing.Status(learnerID)
}

func (api httpAPI) register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	requireHTTPS := api.service.Sessions != nil && api.service.Sessions.secureCookies
	if !requestLoginOriginAllowed(r, requireHTTPS) {
		writeAuthError(w, http.StatusForbidden, errors.New("request origin is not allowed"))
		return
	}
	if api.service.Sessions == nil {
		writeAuthError(w, http.StatusServiceUnavailable, errors.New("account registration is unavailable"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var input loginRequest
	if err := readJSON(r, &input); err != nil {
		writeAuthError(w, http.StatusBadRequest, errors.New("username and password_hash are required"))
		return
	}
	if err := validateUsername(strings.TrimSpace(input.Username)); err != nil {
		writeAuthError(w, http.StatusBadRequest, err)
		return
	}
	passwordInput, err := decodeClientPasswordHash(input.PasswordHash)
	if err != nil {
		writeAuthError(w, http.StatusBadRequest, err)
		return
	}
	for index := range passwordInput {
		passwordInput[index] = 0
	}
	profile, session, err := api.service.Sessions.RegisterLearnerSession(
		api.service, input.Username, input.PasswordHash, r.RemoteAddr, api.service.now(),
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrLoginBusy):
			w.Header().Set("Retry-After", "1")
			writeAuthError(w, http.StatusServiceUnavailable, err)
		case errors.Is(err, ErrLoginRateLimited):
			w.Header().Set("Retry-After", strconv.Itoa(int(loginFailureWindow/time.Second)))
			writeAuthError(w, http.StatusTooManyRequests, err)
		case errors.Is(err, ErrAccountExists):
			writeAuthError(w, http.StatusConflict, err)
		default:
			api.service.Logger.Errorf("create public learner account: %v", err)
			writeAuthError(w, http.StatusInternalServerError, errors.New("could not create account"))
		}
		return
	}
	billing, err := api.billingForLearner(profile.LearnerID)
	if err != nil {
		api.service.Logger.Errorf("load billing status after registration: %v", err)
		writeAuthError(w, http.StatusInternalServerError, errors.New("could not load billing status"))
		return
	}
	http.SetCookie(w, api.service.Sessions.Cookie(session))
	writeJSON(w, http.StatusCreated, authenticatedLearnerResponse{
		Username: session.Username, LearnerID: profile.LearnerID,
		OnboardingRequired: session.OnboardingRequired, Billing: &billing,
	})
}

func (api httpAPI) billingStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok || principal.Role != RoleLearner {
		writeAuthError(w, http.StatusForbidden, errors.New("learner account is required"))
		return
	}
	status, err := api.billingForLearner(principal.LearnerID)
	if err != nil {
		api.service.Logger.Errorf("load billing status: %v", err)
		writeAuthError(w, http.StatusInternalServerError, errors.New("could not load billing status"))
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (api httpAPI) billingCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok || principal.Role != RoleLearner {
		writeAuthError(w, http.StatusForbidden, errors.New("learner account is required"))
		return
	}
	if api.service.Billing == nil {
		writeAuthError(w, http.StatusConflict, ErrSubscriptionAlreadyActive)
		return
	}
	ctx, cancel := contextWithBillingTimeout(r)
	defer cancel()
	redirect, err := api.service.Billing.CreateCheckout(ctx, principal.LearnerID, r.Header.Get("Idempotency-Key"))
	if err != nil {
		switch {
		case errors.Is(err, ErrSubscriptionAlreadyActive), errors.Is(err, ErrBillingCheckoutUnavailable):
			writeAuthError(w, http.StatusConflict, err)
		case errors.Is(err, ErrBillingAccountUnavailable):
			writeAuthError(w, http.StatusBadRequest, err)
		default:
			api.service.Logger.Warnf("create Stripe Checkout learner=%s error=%v", principal.LearnerID, err)
			writeAuthError(w, http.StatusBadGateway, errors.New("Stripe Checkout is temporarily unavailable"))
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"url": redirect})
}

func (api httpAPI) billingPortal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok || principal.Role != RoleLearner {
		writeAuthError(w, http.StatusForbidden, errors.New("learner account is required"))
		return
	}
	if api.service.Billing == nil {
		writeAuthError(w, http.StatusBadRequest, ErrBillingPortalUnavailable)
		return
	}
	ctx, cancel := contextWithBillingTimeout(r)
	defer cancel()
	redirect, err := api.service.Billing.CreatePortal(ctx, principal.LearnerID, r.Header.Get("Idempotency-Key"))
	if err != nil {
		if errors.Is(err, ErrBillingPortalUnavailable) {
			writeAuthError(w, http.StatusBadRequest, err)
		} else {
			api.service.Logger.Warnf("create Stripe portal learner=%s error=%v", principal.LearnerID, err)
			writeAuthError(w, http.StatusBadGateway, errors.New("Stripe billing management is temporarily unavailable"))
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"url": redirect})
}

func (api httpAPI) billingWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if api.service.Billing == nil || api.service.Billing.config.Mode == BillingModeBypass {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maximumStripeWebhookBody)
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		writeAuthError(w, http.StatusBadRequest, errors.New("could not read Stripe webhook body"))
		return
	}
	applied, err := api.service.Billing.ProcessWebhook(payload, r.Header.Get("Stripe-Signature"), api.service.now())
	if err != nil {
		api.service.Logger.Errorf("process Stripe webhook: %v", err)
		writeAuthError(w, http.StatusBadRequest, errors.New("invalid Stripe webhook"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"received": true, "applied": applied})
}

func contextWithBillingTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 20*time.Second)
}
