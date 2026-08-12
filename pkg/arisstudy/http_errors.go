package arisstudy

import (
	"errors"
	"net/http"
)

type httpErrorPayload struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func serviceErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrQueueUnavailable),
		errors.Is(err, ErrAggregateVersionConflict),
		errors.Is(err, ErrWorkspaceConflict),
		errors.Is(err, ErrCourseReleaseChanged):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}

func httpErrorCode(err error, status int) string {
	switch {
	case errors.Is(err, ErrQueueUnavailable):
		return "queue_unavailable"
	case errors.Is(err, ErrAggregateVersionConflict):
		return "aggregate_conflict"
	case errors.Is(err, ErrWorkspaceConflict):
		return "workspace_conflict"
	case errors.Is(err, ErrCourseReleaseChanged):
		return "course_release_changed"
	case errors.Is(err, ErrUnauthenticated):
		return "unauthenticated"
	case errors.Is(err, ErrInvalidCredentials):
		return "invalid_credentials"
	case errors.Is(err, ErrLoginRateLimited):
		return "rate_limited"
	case errors.Is(err, ErrLoginBusy):
		return "service_busy"
	case errors.Is(err, ErrAccountExists):
		return "account_exists"
	case errors.Is(err, ErrIdempotencyConflict):
		return "idempotency_key_conflict"
	case errors.Is(err, ErrIdempotencyPending):
		return "idempotency_pending"
	case errors.Is(err, ErrIdempotencyClaimLost):
		return "idempotency_claim_lost"
	case errors.Is(err, ErrSubscriptionRequired):
		return "subscription_required"
	case errors.Is(err, ErrSubscriptionAlreadyActive):
		return "subscription_active"
	case errors.Is(err, ErrBillingPortalUnavailable):
		return "billing_portal_unavailable"
	case errors.Is(err, ErrBillingCheckoutUnavailable):
		return "billing_checkout_unavailable"
	case errors.Is(err, ErrBillingAccountUnavailable):
		return "billing_account_unavailable"
	}
	switch status {
	case http.StatusUnauthorized:
		return "unauthenticated"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusPaymentRequired:
		return "subscription_required"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusPreconditionRequired:
		return "precondition_required"
	case http.StatusRequestEntityTooLarge:
		return "request_too_large"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusServiceUnavailable:
		return "service_unavailable"
	case http.StatusInternalServerError:
		return "internal_error"
	case http.StatusBadGateway:
		return "upstream_error"
	default:
		return "bad_request"
	}
}

func writeJSONError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, httpErrorPayload{Error: err.Error(), Code: httpErrorCode(err, status)})
}
