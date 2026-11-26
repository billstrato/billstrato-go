// Package billstrato is the Go library for the Billstrato API: one billing layer
// for Stripe, PayPal, Mollie, Klarna, the App Store and Google Play.
//
// Use it on your server with a secret key (sk_test_… or sk_live_…):
//
//	client, err := billstrato.New(os.Getenv("BILLSTRATO_SECRET_KEY"))
//	info, err := client.Customers.Info(ctx, "user_42")
//	if info.HasEntitlement("pro") { … }
//
// Every call takes a context, retries safely on rate limits and network errors,
// sends an idempotency key with every write, and returns *Error with the API's
// error code when something is refused.
package billstrato

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mathrand "math/rand/v2"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Version of this library.
const Version = "0.1.0"

// DefaultBaseURL is the production API. Sandbox and production share it: the key decides.
const DefaultBaseURL = "https://api.billstrato.com/api/v1"

// Environment is the side of a project a key belongs to.
type Environment string

const (
	Sandbox    Environment = "sandbox"
	Production Environment = "production"
)

// Client talks to the Billstrato API. It is safe for concurrent use.
type Client struct {
	key        string
	baseURL    string
	http       *http.Client
	maxRetries int
	userAgent  string
	sleep      func(context.Context, time.Duration) error

	Customers     *CustomersService
	Credits       *CreditsService
	Checkout      *CheckoutService
	Subscriptions *SubscriptionsService
	Refunds       *RefundsService
	Orders        *OrdersService
	Transactions  *TransactionsService
	Catalog       *CatalogService
	Endpoints     *EndpointsService
	Events        *EventsService
	Analytics     *AnalyticsService
	Referrals     *ReferralsService
	Legal         *LegalService
	Project       *ProjectService
	Providers     *ProvidersService
	Imports       *ImportsService
	Health        *HealthService
}

// Option changes how a Client works.
type Option func(*Client)

// WithBaseURL points the client at another API, for example a local one in tests.
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }

// WithHTTPClient sets the HTTP client, for proxies or custom transports. Its
// Timeout applies to each attempt.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithMaxRetries sets how often a failed call is tried again (default 2).
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = max(n, 0) } }

// WithTimeout sets the timeout of each attempt (default 30 seconds).
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		h := *c.http
		h.Timeout = d
		c.http = &h
	}
}

// WithAppInfo adds your application to the User-Agent, which helps support.
func WithAppInfo(name, version string) Option {
	return func(c *Client) { c.userAgent += " " + name + "/" + version }
}

// ErrPublishableKey is returned by New for a pk_ key: those belong in browsers and apps.
var ErrPublishableKey = errors.New("billstrato: this is a publishable key (pk_); the server library needs a secret key (sk_test_ or sk_live_)")

// New creates a client for a secret key. The key decides sandbox or production.
func New(secretKey string, opts ...Option) (*Client, error) {
	secretKey = strings.TrimSpace(secretKey)
	switch {
	case strings.HasPrefix(secretKey, "pk_"):
		return nil, ErrPublishableKey
	case secretKey == "":
		return nil, errors.New("billstrato: the secret key is empty")
	}
	c := &Client{
		key:        secretKey,
		baseURL:    DefaultBaseURL,
		http:       &http.Client{Timeout: 30 * time.Second},
		maxRetries: 2,
		userAgent:  fmt.Sprintf("billstrato-go/%s (%s)", Version, runtime.Version()),
		sleep:      sleepCtx,
	}
	for _, o := range opts {
		o(c)
	}
	c.Customers = &CustomersService{c}
	c.Credits = &CreditsService{c}
	c.Checkout = &CheckoutService{c}
	c.Subscriptions = &SubscriptionsService{c}
	c.Refunds = &RefundsService{c}
	c.Orders = &OrdersService{c}
	c.Transactions = &TransactionsService{c}
	c.Catalog = newCatalog(c)
	c.Endpoints = &EndpointsService{c}
	c.Events = &EventsService{c}
	c.Analytics = &AnalyticsService{c}
	c.Referrals = &ReferralsService{c}
	c.Legal = &LegalService{c}
	c.Project = &ProjectService{c}
	c.Providers = &ProvidersService{c}
	c.Imports = &ImportsService{c}
	c.Health = &HealthService{c}
	return c, nil
}

// Environment tells from the key whether calls go to the sandbox or to production.
// Keys without a known prefix (for example service keys) report production.
func (c *Client) Environment() Environment {
	if strings.HasPrefix(c.key, "sk_test_") {
		return Sandbox
	}
	return Production
}

// RequestOption changes one call.
type RequestOption func(*request)

type request struct {
	idempotencyKey string
	headers        http.Header
}

// WithIdempotencyKey sets the key that makes a write safe to repeat. Without it
// every write gets a random key that is reused for the retries of that call.
// Set your own to make a write safe across process restarts, for example the id
// of the order in your database.
func WithIdempotencyKey(key string) RequestOption { return func(r *request) { r.idempotencyKey = key } }

// WithHeader adds an HTTP header to one call.
func WithHeader(name, value string) RequestOption {
	return func(r *request) {
		if r.headers == nil {
			r.headers = http.Header{}
		}
		r.headers.Add(name, value)
	}
}

// call describes one API route for the transport.
type call struct {
	method string
	path   string
	query  url.Values
	body   any
	// unsafe marks writes that must not run twice and that the API does not
	// deduplicate: they are only retried when the API answered 429 (refused
	// before it did anything).
	unsafe bool
}

// do runs a call with retries and decodes the answer into out (may be nil).
func (c *Client) do(ctx context.Context, cl call, out any, opts []RequestOption) error {
	var r request
	for _, o := range opts {
		o(&r)
	}
	if cl.method != http.MethodGet && r.idempotencyKey == "" {
		r.idempotencyKey = newIdempotencyKey()
	}
	var payload []byte
	if cl.body != nil {
		b, err := json.Marshal(cl.body)
		if err != nil {
			return fmt.Errorf("billstrato: encode request: %w", err)
		}
		payload = b
	}
	u := c.baseURL + cl.path
	if len(cl.query) > 0 {
		u += "?" + cl.query.Encode()
	}
	for attempt := 0; ; attempt++ {
		status, header, body, err := c.once(ctx, cl.method, u, payload, &r)
		retry, wait := c.shouldRetry(ctx, cl, attempt, status, header, body, err)
		if retry {
			if serr := c.sleep(ctx, wait); serr != nil {
				return serr
			}
			continue
		}
		if err != nil {
			return &Error{Code: CodeConnection, Message: err.Error(), cause: err}
		}
		if status >= 300 {
			return parseError(status, header, body)
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(unwrap(body), out); err != nil {
			return &Error{StatusCode: status, Code: CodeDecode, Message: "the answer could not be read: " + err.Error(), RequestID: header.Get("X-Request-Id"), Body: body, cause: err}
		}
		return nil
	}
}

func (c *Client) once(ctx context.Context, method, u string, payload []byte, r *request) (int, http.Header, []byte, error) {
	var rd io.Reader
	if payload != nil {
		rd = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", r.idempotencyKey)
	}
	for k, vs := range r.headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return 0, nil, nil, err
	}
	return resp.StatusCode, resp.Header, body, nil
}

func (c *Client) shouldRetry(ctx context.Context, cl call, attempt, status int, header http.Header, body []byte, err error) (bool, time.Duration) {
	if attempt >= c.maxRetries {
		return false, 0
	}
	if err != nil {
		if ctx.Err() != nil {
			return false, 0 // the caller gave up
		}
		// The request may have arrived: only repeat what is safe to repeat.
		return !cl.unsafe, backoff(attempt)
	}
	switch status {
	case http.StatusConflict:
		// The first request with the same idempotency key is still running:
		// waiting is safe, the key makes sure the write happens once.
		var e struct {
			Code string `json:"error_code"`
		}
		if json.Unmarshal(body, &e) == nil && e.Code == CodeRequestInProgress {
			return true, backoff(attempt)
		}
		return false, 0
	case http.StatusTooManyRequests:
		return true, retryAfter(header, attempt)
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		if cl.unsafe {
			return false, 0
		}
		return true, retryAfter(header, attempt)
	}
	return false, 0
}

func backoff(attempt int) time.Duration {
	d := 500 * time.Millisecond * time.Duration(math.Pow(2, float64(attempt)))
	d = min(d, 8*time.Second)
	return d/2 + time.Duration(mathrand.Int64N(int64(d/2)+1))
}

func retryAfter(h http.Header, attempt int) time.Duration {
	if v := h.Get("Retry-After"); v != "" {
		if s, err := strconv.Atoi(v); err == nil && s >= 0 {
			return min(time.Duration(s)*time.Second, 60*time.Second)
		}
		if t, err := http.ParseTime(v); err == nil {
			return min(max(time.Until(t), 0), 60*time.Second)
		}
	}
	return backoff(attempt)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// unwrap returns the "result" of an engine answer; list routes answer bare.
func unwrap(body []byte) []byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return trimmed
	}
	var env map[string]json.RawMessage
	if json.Unmarshal(trimmed, &env) == nil {
		if r, ok := env["result"]; ok && len(env) == 1 {
			return r
		}
	}
	return trimmed
}

func newIdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "sdk-go-" + hex.EncodeToString(b)
}

// Pointer helpers for optional fields.

// String returns a pointer to v.
func String(v string) *string { return &v }

// Int32 returns a pointer to v.
func Int32(v int32) *int32 { return &v }

// Int64 returns a pointer to v.
func Int64(v int64) *int64 { return &v }

// Bool returns a pointer to v.
func Bool(v bool) *bool { return &v }

// Time returns a pointer to v.
func Time(v time.Time) *time.Time { return &v }
