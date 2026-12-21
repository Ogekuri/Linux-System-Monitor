// Package alerting implements alert hysteresis, anti-flood controls, and parallel Pushover and Web Push delivery.
package alerting

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultPushoverEndpoint is the hardcoded production Pushover v1 Messages API URL.
	// @brief Define the production Pushover HTTPS endpoint URL.
	// @details Not exposed in user configuration; overridden only via Go options in automated tests.
	// @satisfies CTN-021 REQ-085
	DefaultPushoverEndpoint = "https://api.pushover.net/1/messages.json"

	defaultPushoverTimeout = 10 * time.Second
	emergencyRetrySeconds  = 60
	emergencyExpireSeconds = 1800
	maxResponseBodyBytes   = 4096
)

// PushoverMessage describes one outbound notification payload delivered via Pushover v1 API.
// @brief Carry Pushover notification title, message body, priority, and timestamp.
// @details Credentials are passed separately to PushoverClient.Send and never stored in message logs or snapshots.
// @satisfies CTN-020 DES-123 REQ-085
type PushoverMessage struct {
	Title     string
	Message   string
	Priority  int
	Timestamp time.Time
}

// PushoverClient delivers HTTPS form-encoded notifications from THR:main#alerting and the dashboard test handler.
// @brief Encapsulate Pushover v1 HTTPS notification delivery with secret redaction.
// @details Uses only Go standard library net/http and supports injectable endpoint and HTTP client for tests.
// @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-122 DES-123 REQ-085 REQ-086
type PushoverClient struct {
	endpoint   string
	httpClient *http.Client
}

// NewPushoverClient constructs a PushoverClient using the hardcoded production endpoint unless overridden for tests.
// @brief Create a Pushover v1 HTTP client with bounded timeout.
// @details Defaults endpoint to DefaultPushoverEndpoint and httpClient to a 10-second timeout client.
// @param endpoint Optional test override URL; empty selects DefaultPushoverEndpoint.
// @param httpClient Optional test HTTP client; nil uses a standard library client with 10s timeout.
// @return Initialized PushoverClient pointer.
// @satisfies CTN-018 CTN-021 DES-123 REQ-085
func NewPushoverClient(endpoint string, httpClient *http.Client) *PushoverClient {
	ep := strings.TrimSpace(endpoint)
	if ep == "" {
		ep = DefaultPushoverEndpoint
	}
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: defaultPushoverTimeout}
	}
	return &PushoverClient{
		endpoint:   ep,
		httpClient: client,
	}
}

// Endpoint returns the configured Pushover API endpoint URL.
// @brief Return the active Pushover endpoint URL used by this client.
// @details Complexity: O(1).
// @return Endpoint URL string.
// @satisfies CTN-021 DES-123
func (c *PushoverClient) Endpoint() string {
	return c.endpoint
}

// RedactSecrets replaces any raw or URL-encoded credential tokens in text with [REDACTED].
// @brief Scrub pushover-token and pushover-user values from error or log strings.
// @details Complexity: O(N) over input length. Side effects: none.
// @param text Input diagnostic or error message.
// @param token Pushover API token to redact.
// @param user Pushover user key to redact.
// @return Sanitized text guaranteed not to contain token or user values.
// @satisfies CTN-020 DES-123 REQ-086
func RedactSecrets(text, token, user string) string {
	return RedactSecretList(text, token, user)
}

// RedactSecretList replaces any raw or URL-encoded secret values in text with [REDACTED].
// @brief Scrub Pushover tokens, VAPID private keys, and Web Push subscription secrets from text.
// @details Complexity: O(N*S) over text length N and secret count S. Side effects: none.
// @param text Input diagnostic or error message.
// @param secrets Variadic list of secret strings to redact.
// @return Sanitized text guaranteed not to contain any non-empty secret value.
// @satisfies CTN-020 DES-123 DES-129 REQ-086
func RedactSecretList(text string, secrets ...string) string {
	sanitized := text
	for _, secret := range secrets {
		s := strings.TrimSpace(secret)
		if s == "" {
			continue
		}
		sanitized = strings.ReplaceAll(sanitized, s, "[REDACTED]")
		if escaped := url.QueryEscape(s); escaped != s && escaped != "" {
			sanitized = strings.ReplaceAll(sanitized, escaped, "[REDACTED]")
		}
	}
	return sanitized
}

// PushoverTestFailure describes a failed test delivery without exposing credentials or raw provider detail.
// @brief Reduce a PushoverClient.Send error to a credential-free status summary for test responses.
// @details Complexity: O(N) over the error text. Side effects: none.
// @param err Delivery error returned by PushoverClient.Send.
// @return "Pushover provider returned HTTP <status>" for HTTP rejections, or "Pushover delivery failed" otherwise.
// @satisfies CTN-020 REQ-159
func PushoverTestFailure(err error) string {
	var status int
	if n, scanErr := fmt.Sscanf(err.Error(), "pushover HTTP %d", &status); n == 1 && scanErr == nil {
		return fmt.Sprintf("Pushover provider returned HTTP %d", status)
	}
	return "Pushover delivery failed"
}

type pushoverAPIResponse struct {
	Status  int      `json:"status"`
	Request string   `json:"request"`
	Errors  []string `json:"errors"`
}

// Send submits one form-encoded POST request to the Pushover Messages v1 API.
// @brief Deliver one alert notification over HTTPS POST application/x-www-form-urlencoded.
// @details Sends token, user, title, message, priority, and timestamp; adds retry=60 and expire=1800 when priority == 2. Redacts credentials from any returned error.
// @param ctx Context bounding the outbound HTTP request.
// @param token Pushover application API token.
// @param user Pushover destination user or group key.
// @param msg Notification content and metadata.
// @return Nil on Pushover status=1 HTTP 2xx delivery, or a credential-redacted error.
// @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-123 REQ-085 REQ-086
func (c *PushoverClient) Send(ctx context.Context, token, user string, msg PushoverMessage) error {
	tok := strings.TrimSpace(token)
	usr := strings.TrimSpace(user)
	if tok == "" || usr == "" {
		return fmt.Errorf("pushover credentials are incomplete")
	}

	ts := msg.Timestamp.UTC()
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	form := url.Values{}
	form.Set("token", tok)
	form.Set("user", usr)
	form.Set("title", msg.Title)
	form.Set("message", msg.Message)
	form.Set("priority", strconv.Itoa(msg.Priority))
	form.Set("timestamp", strconv.FormatInt(ts.Unix(), 10))
	if msg.Priority == 2 {
		form.Set("retry", strconv.Itoa(emergencyRetrySeconds))
		form.Set("expire", strconv.Itoa(emergencyExpireSeconds))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("pushover request build failed: %s", RedactSecrets(err.Error(), tok, usr))
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "systemmonitor")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("pushover request failed: %s", RedactSecrets(err.Error(), tok, usr))
	}
	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	var apiResp pushoverAPIResponse
	parsed := json.Unmarshal(body, &apiResp) == nil

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if !parsed || apiResp.Status == 1 {
			return nil
		}
		errMsg := strings.Join(apiResp.Errors, "; ")
		if errMsg == "" {
			errMsg = fmt.Sprintf("api returned status=%d", apiResp.Status)
		}
		return fmt.Errorf("pushover API rejected notification: %s", RedactSecrets(errMsg, tok, usr))
	}

	detail := ""
	if parsed && len(apiResp.Errors) > 0 {
		detail = strings.Join(apiResp.Errors, "; ")
	} else {
		detail = strings.TrimSpace(string(body))
	}
	if detail != "" {
		return fmt.Errorf("pushover HTTP %d: %s", resp.StatusCode, RedactSecrets(detail, tok, usr))
	}
	return fmt.Errorf("pushover HTTP %d", resp.StatusCode)
}
