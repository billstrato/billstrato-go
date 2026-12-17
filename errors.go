package billstrato

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Error is every refusal of the API, and every transport problem.
//
// Code is the API's error_code, stable and meant for code: compare with
// errors.Is(err, billstrato.ErrInsufficientCredits) or IsCode(err, "billstrato.already_subscribed").
type Error struct {
	// StatusCode is the HTTP status, 0 for transport problems.
	StatusCode int
	// Code is the machine-readable error code, e.g. "billstrato.insufficient_credits".
	Code string
	// Message is a sentence for developers. Do not show it to end users unchanged.
	Message string
	// FieldErrors lists invalid fields of the request, if any.
	FieldErrors map[string][]string
	// RequestID identifies the request in Billstrato's logs. Include it when you ask for help.
	RequestID string
	// Body is the raw answer.
	Body  []byte
	cause error
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("billstrato: ")
	if e.StatusCode != 0 {
		fmt.Fprintf(&b, "%d ", e.StatusCode)
	}
	b.WriteString(e.Code)
	if e.Message != "" {
		b.WriteString(": " + e.Message)
	}
	for f, problems := range e.FieldErrors {
		fmt.Fprintf(&b, " [%s: %s]", f, strings.Join(problems, ", "))
	}
	if e.RequestID != "" {
		b.WriteString(" (request " + e.RequestID + ")")
	}
	return b.String()
}

// Unwrap returns the transport error, if any.
func (e *Error) Unwrap() error { return e.cause }

// Is makes errors.Is(err, ErrX) compare error codes.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.StatusCode == 0 && t.Code != "" && t.Code == e.Code
}

// Retryable reports whether trying the same call later can succeed.
func (e *Error) Retryable() bool {
	return e.StatusCode == 0 || e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}

// IsCode reports whether err is an *Error with this code.
func IsCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// Codes of the library itself.
const (
	CodeConnection = "billstrato.connection_failed"
	CodeDecode     = "billstrato.unreadable_answer"
)

// Codes the API uses often. The list is not complete: compare Code with any
// value from the API reference.
const (
	CodeInvalidRequest           = "invalid_request"
	CodeUnauthorized             = "invalid_authorization_header"
	CodeKeyScope                 = "billstrato.key_scope"
	CodeDpaRequired              = "billstrato.dpa_required"
	CodeBillingRequired          = "billstrato.billing_required"
	CodeCustomerNotFound         = "billstrato.customer_not_found"
	CodeInsufficientCredits      = "billstrato.insufficient_credits"
	CodeAlreadySubscribed        = "billstrato.already_subscribed"
	CodeAlreadyOwned             = "billstrato.already_owned"
	CodeEntitlementRequiredToBuy = "billstrato.entitlement_required_to_buy" // the product is only for holders of an entitlement
	CodeNoProvider               = "billstrato.no_provider"
	CodeProviderNotConnected     = "billstrato.provider_not_connected"
	CodeProviderCannot           = "billstrato.provider_cannot"
	CodeDiscountNotValid         = "billstrato.discount_not_valid"
	CodeDiscountValueFixed       = "billstrato.discount_value_fixed" // the value of a code cannot change: create a new code
	CodeActiveStoreSubscription  = "billstrato.active_store_subscription"
	CodeSandboxCustomerLimit     = "billstrato.sandbox_customer_limit"
	CodeIdempotencyKeyReused     = "billstrato.idempotency_key_reused"
	CodeRequestInProgress        = "billstrato.request_in_progress"
	CodeGrantNotEditable         = "billstrato.grant_not_editable"
	CodeInvalidPeriod            = "billstrato.invalid_period"
	CodeInvalidExpiry            = "billstrato.invalid_expiry"
)

// Sentinel errors for errors.Is.
var (
	ErrInsufficientCredits      = &Error{Code: CodeInsufficientCredits}
	ErrAlreadySubscribed        = &Error{Code: CodeAlreadySubscribed}
	ErrAlreadyOwned             = &Error{Code: CodeAlreadyOwned}
	ErrEntitlementRequiredToBuy = &Error{Code: CodeEntitlementRequiredToBuy}
	ErrCustomerNotFound         = &Error{Code: CodeCustomerNotFound}
	ErrNoProvider               = &Error{Code: CodeNoProvider}
	ErrActiveStoreSubscription  = &Error{Code: CodeActiveStoreSubscription}
	ErrDpaRequired              = &Error{Code: CodeDpaRequired}
	ErrBillingRequired          = &Error{Code: CodeBillingRequired}
)

func parseError(status int, h http.Header, body []byte) *Error {
	e := &Error{StatusCode: status, RequestID: h.Get("X-Request-Id"), Body: body}
	var raw struct {
		Error       string              `json:"error"`
		Message     string              `json:"message"`
		Code        string              `json:"error_code"`
		FieldErrors map[string][]string `json:"field_errors"`
	}
	if json.Unmarshal(body, &raw) == nil {
		e.Code, e.Message, e.FieldErrors = raw.Code, raw.Error, raw.FieldErrors
		if e.Message == "" {
			e.Message = raw.Message
		}
	}
	if e.Code == "" {
		e.Code = "http_" + fmt.Sprint(status)
	}
	if e.Message == "" {
		e.Message = http.StatusText(status)
	}
	return e
}
