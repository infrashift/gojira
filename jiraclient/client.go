// Package jira calls Jira REST APIs v3, v2, and Agile v1.0 with bounded retries.
package jiraclient

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
	"github.com/infrashift/gojira/jiraclient/markup"
)

const (
	defaultTimeout   = 30 * time.Second
	maxResponseBytes = 16 << 20
	maxRetries       = 3
	maxRetryDelay    = 60 * time.Second
	maxErrorBody     = 512
)

// Site types select Jira Cloud or Jira Server and Data Center behavior.
const (
	DeploymentCloud  = "cloud"
	DeploymentServer = "server"
)

// Authentication modes and REST API versions of Config.
const (
	AuthBasic   = "basic"
	AuthPAT     = "pat"
	APIVersion3 = "3"
	APIVersion2 = "2"
)

// Error is an immutable sentinel error for Jira client checks.
type Error string

// Error returns the error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "jira error must not be empty")
	assert.That(string(e) != "", "jira error string must stay set")
	return string(e)
}

const (
	errBadConfig     Error = "jira: invalid client config"
	errBadRequest    Error = "jira: invalid request"
	errBadResponse   Error = "jira: invalid response"
	errResponseLimit Error = "jira: response exceeds the size limit"
)

// APIError captures a structured HTTP error response from Jira.
type APIError struct {
	StatusCode    int               `json:"status_code"`
	ErrorMessages []string          `json:"errorMessages,omitempty"`
	Errors        map[string]string `json:"errors,omitempty"`
	RawBody       string            `json:"raw_body,omitempty"`
}

// Error returns a concise description of the Jira API error.
func (e *APIError) Error() string {
	assert.That(e != nil, "APIError receiver must not be nil")
	assert.That(e.StatusCode >= 0, "status code must not be negative")
	if len(e.ErrorMessages) > 0 {
		return fmt.Sprintf("jira HTTP %d: %s", e.StatusCode, strings.Join(e.ErrorMessages, "; "))
	}
	if len(e.Errors) > 0 {
		keys := make([]string, 0, len(e.Errors))
		for k := range e.Errors {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+": "+e.Errors[k])
		}
		return fmt.Sprintf("jira HTTP %d: %s", e.StatusCode, strings.Join(parts, "; "))
	}
	if e.RawBody != "" {
		return fmt.Sprintf("jira HTTP %d: %s", e.StatusCode, e.RawBody)
	}
	return fmt.Sprintf("jira HTTP %d", e.StatusCode)
}

// Config configures a Jira HTTP Client.
type Config struct {
	BaseURL    string
	Email      string
	APIToken   string
	PAT        string
	AuthMode   string
	APIVersion string
	// Set "cloud", "server", or nothing. Nothing selects cloud for REST v3
	// and for atlassian.net hosts, and server for all other REST v2 hosts.
	Deployment string
	// Fields maps logical fields such as story points to custom field IDs.
	Fields     FieldMap
	HTTPClient *http.Client
	RetryDelay time.Duration
	// Limiter, when set, controls the request rate. The client calls Wait
	// before each request, a retry included. A *rate.Limiter of
	// golang.org/x/time/rate obeys this interface.
	Limiter Limiter
	// UserAgent is the User-Agent header. Nothing selects DefaultUserAgent.
	UserAgent string
}

// Limiter controls the request rate of a Client.
type Limiter interface {
	Wait(ctx context.Context) error
}

// DefaultUserAgent is the User-Agent header when Config.UserAgent is empty.
const DefaultUserAgent = "gojira"

// Client executes authenticated HTTP requests against Jira REST endpoints.
type Client struct {
	baseURL    string
	authHeader string
	apiVersion string
	cloud      bool
	fields     FieldMap
	httpClient *http.Client
	retryDelay time.Duration
	limiter    Limiter
	userAgent  string
}

// New builds a Jira Client from cfg.
func New(cfg Config) (*Client, error) {
	assert.That(maxRetries > 0, "maxRetries must stay positive")
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("%w: base_url is empty", errBadConfig)
	}
	if _, err := url.ParseRequestURI(base); err != nil {
		return nil, fmt.Errorf("%w: base_url: %w", errBadConfig, err)
	}
	authHeader, err := buildAuthHeader(cfg)
	if err != nil {
		return nil, err
	}
	ver := strings.TrimSpace(cfg.APIVersion)
	if ver == "" {
		ver = APIVersion3
	}
	if ver != APIVersion3 && ver != APIVersion2 {
		return nil, fmt.Errorf("%w: api_version %q must be 2 or 3", errBadConfig, ver)
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: defaultTimeout}
	}
	delay := cfg.RetryDelay
	if delay <= 0 {
		delay = 250 * time.Millisecond
	}
	cloud, err := resolveDeployment(cfg.Deployment, base, ver)
	if err != nil {
		return nil, err
	}
	c := &Client{
		baseURL:    base,
		authHeader: authHeader,
		apiVersion: ver,
		cloud:      cloud,
		fields:     cfg.Fields.withDefaults(),
		httpClient: hc,
		retryDelay: delay,
		limiter:    cfg.Limiter,
		userAgent:  cmp.Or(strings.TrimSpace(cfg.UserAgent), DefaultUserAgent),
	}
	assert.That(c.baseURL != "" && c.httpClient != nil, "client fields must be set")
	return c, nil
}

func resolveDeployment(name, base, ver string) (bool, error) {
	assert.That(base != "", "base URL must not be empty")
	assert.That(ver == APIVersion3 || ver == APIVersion2, "API version must be valid")
	switch strings.ToLower(strings.TrimSpace(name)) {
	case DeploymentCloud:
		return true, nil
	case DeploymentServer:
		return false, nil
	case "":
		u, err := url.Parse(base)
		if err != nil {
			return false, fmt.Errorf("%w: base_url: %w", errBadConfig, err)
		}
		host := strings.ToLower(u.Hostname())
		atlassian := strings.HasSuffix(host, ".atlassian.net") || strings.HasSuffix(host, ".jira.com")
		return ver == APIVersion3 || atlassian, nil
	default:
		return false, fmt.Errorf("%w: deployment %q must be cloud or server", errBadConfig, name)
	}
}

// Cloud reports whether the client uses Jira Cloud payloads and endpoints.
func (c *Client) Cloud() bool {
	assert.That(c != nil, "client must not be nil")
	assert.That(c.apiVersion != "", "API version must be set")
	return c.cloud
}

// Fields returns the active custom field map.
func (c *Client) Fields() FieldMap {
	assert.That(c != nil, "client must not be nil")
	assert.That(c.fields.StoryPoints != "" && c.fields.Sprint != "", "field map must hold IDs")
	return c.fields
}

// SetFields replaces the custom field map. Empty entries keep the current IDs.
func (c *Client) SetFields(m FieldMap) {
	assert.That(c != nil, "client must not be nil")
	if strings.TrimSpace(m.StoryPoints) != "" {
		c.fields.StoryPoints = strings.TrimSpace(m.StoryPoints)
	}
	if strings.TrimSpace(m.Sprint) != "" {
		c.fields.Sprint = strings.TrimSpace(m.Sprint)
	}
	assert.That(c.fields.StoryPoints != "" && c.fields.Sprint != "", "field map must keep IDs")
}

// BaseURL returns the Jira site URL without a slash at the end.
func (c *Client) BaseURL() string {
	assert.That(c != nil, "client must not be nil")
	assert.That(c.baseURL != "", "base URL must not be empty")
	return c.baseURL
}

// BrowseURL returns the web URL of an issue key.
func (c *Client) BrowseURL(key string) string {
	assert.That(c != nil, "client must not be nil")
	assert.That(c.baseURL != "", "base URL must not be empty")
	return c.baseURL + "/browse/" + url.PathEscape(strings.TrimSpace(key))
}

func buildAuthHeader(cfg Config) (string, error) {
	assert.That(AuthBasic == "basic" && AuthPAT == "pat", "auth constants must stay valid")
	mode := strings.ToLower(strings.TrimSpace(cfg.AuthMode))
	if mode == "" {
		mode = AuthBasic
	}
	if mode == AuthPAT {
		if strings.TrimSpace(cfg.PAT) == "" {
			return "", fmt.Errorf("%w: PAT is empty for pat auth mode", errBadConfig)
		}
		return "Bearer " + strings.TrimSpace(cfg.PAT), nil
	}
	if mode != AuthBasic {
		return "", fmt.Errorf("%w: unknown auth mode %q", errBadConfig, mode)
	}
	if strings.TrimSpace(cfg.Email) == "" || strings.TrimSpace(cfg.APIToken) == "" {
		return "", fmt.Errorf("%w: email and api_token are required for basic auth", errBadConfig)
	}
	creds := base64.StdEncoding.EncodeToString([]byte(cfg.Email + ":" + cfg.APIToken))
	assert.That(creds != "", "base64 basic credentials must not be empty")
	return "Basic " + creds, nil
}

// APIVersion returns the active Jira REST API version ("3" or "2").
func (c *Client) APIVersion() string {
	assert.That(c != nil, "client must not be nil")
	assert.That(c.apiVersion == "3" || c.apiVersion == "2", "apiVersion must be 2 or 3")
	return c.apiVersion
}

// PlatformPath builds a versioned Jira platform REST path.
func (c *Client) PlatformPath(subpath string) string {
	assert.That(c != nil, "client must not be nil")
	clean := strings.TrimPrefix(subpath, "/")
	path := "/rest/api/" + c.apiVersion + "/" + clean
	assert.That(strings.HasPrefix(path, "/rest/api/"), "platform path must start with /rest/api/")
	return path
}

// AgilePath builds a Jira Software Agile REST API v1.0 path.
func (c *Client) AgilePath(subpath string) string {
	assert.That(c != nil, "client must not be nil")
	clean := strings.TrimPrefix(subpath, "/")
	path := "/rest/agile/1.0/" + clean
	assert.That(strings.HasPrefix(path, "/rest/agile/1.0/"), "agile path must start with /rest/agile/1.0/")
	return path
}

// RichText encodes Markdown as ADF v1 for REST v3 or Wiki Markup for REST v2.
func (c *Client) RichText(md string) any {
	assert.That(c != nil, "client must not be nil")
	if c.apiVersion == APIVersion2 {
		out := markup.MarkdownToWiki(md)
		assert.That(c.apiVersion == "2", "v2 must produce wiki markup")
		return out
	}
	doc := markup.MarkdownToADF(md)
	assert.That(doc.Type == "doc", "v3 must produce ADF document")
	return doc
}

// Do sends a JSON request and decodes the response into out when out is non-nil.
func (c *Client) Do(ctx context.Context, method, rawPath string, query url.Values, body, out any) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("%w: marshal body: %w", errBadRequest, err)
		}
		payload = b
	}
	_, respBytes, err := c.RawRequest(ctx, method, rawPath, query, payload)
	if err != nil {
		return err
	}
	if out == nil || len(respBytes) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBytes, out); err != nil {
		return fmt.Errorf("jira: decode response: %w", err)
	}
	assert.That(method != "", "HTTP method must not be empty")
	return nil
}

// RawRequest runs an authenticated request with bounded retries on HTTP 429 and 503.
func (c *Client) RawRequest(ctx context.Context, method, rawPath string, query url.Values, payload []byte) (int, []byte, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	targetURL, err := c.buildURL(rawPath, query)
	if err != nil {
		return 0, nil, err
	}
	idempotent := isIdempotent(method)
	var lastStatus int
	var lastBody []byte
	for attempt := 0; attempt <= maxRetries; attempt++ {
		status, data, retryAfter, reqErr := c.sendOnce(ctx, method, targetURL, "application/json", payload, false)
		lastStatus, lastBody = status, data
		if !shouldRetry(status, reqErr, idempotent) || attempt == maxRetries || ctx.Err() != nil {
			if reqErr != nil {
				return 0, nil, reqErr
			}
			break
		}
		if err := waitRetry(ctx, c.computeDelay(attempt, retryAfter)); err != nil {
			return 0, nil, err
		}
	}
	assert.That(lastStatus >= 0, "HTTP status must stay non-negative")
	if lastStatus < 200 || lastStatus >= 300 {
		return lastStatus, lastBody, decodeAPIError(lastStatus, lastBody)
	}
	return lastStatus, lastBody, nil
}

// UploadMultipart posts a file attachment with X-Atlassian-Token: no-check.
func (c *Client) UploadMultipart(ctx context.Context, rawPath, fieldName, fileName string, content []byte, out any) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	assert.That(fieldName != "" && fileName != "", "multipart field and file names must not be empty")
	targetURL, err := c.buildURL(rawPath, nil)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(fieldName, fileName)
	if err != nil {
		return err
	}
	if _, err := part.Write(content); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}
	status, data, _, err := c.sendOnce(ctx, http.MethodPost, targetURL, mw.FormDataContentType(), buf.Bytes(), true)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return decodeAPIError(status, data)
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

func isIdempotent(method string) bool {
	assert.That(len(method) < 16, "HTTP method must stay short")
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	default:
		assert.That(method != http.MethodGet, "GET must be idempotent")
		return false
	}
}

// shouldRetry retries HTTP 429 for every method. It retries HTTP 502, 503,
// 504, and transport errors only for idempotent methods, because Jira can
// apply a POST before the gateway fails.
func shouldRetry(status int, reqErr error, idempotent bool) bool {
	assert.That(status >= 0, "status must not be negative")
	if reqErr != nil {
		return idempotent && !errors.Is(reqErr, errResponseLimit)
	}
	switch status {
	case http.StatusTooManyRequests:
		return true
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return idempotent
	default:
		assert.That(status != http.StatusTooManyRequests, "429 must retry")
		return false
	}
}

func (c *Client) buildURL(rawPath string, query url.Values) (string, error) {
	assert.That(c != nil, "client must not be nil")
	clean := strings.TrimSpace(rawPath)
	if clean == "" {
		return "", fmt.Errorf("%w: path is empty", errBadRequest)
	}
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	full := c.baseURL + clean
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(full, "?") {
			sep = "&"
		}
		full += sep + query.Encode()
	}
	assert.That(strings.HasPrefix(full, c.baseURL), "full URL must start with base URL")
	return full, nil
}

func (c *Client) sendOnce(ctx context.Context, method, targetURL, contentType string, payload []byte, noCheck bool) (int, []byte, string, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if c.limiter != nil {
		if err := c.limiter.Wait(ctx); err != nil {
			return 0, nil, "", fmt.Errorf("jira: rate limiter: %w", err)
		}
	}
	var reader io.Reader
	if len(payload) > 0 {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(strings.TrimSpace(method)), targetURL, reader)
	if err != nil {
		return 0, nil, "", err
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if len(payload) > 0 && contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if noCheck {
		req.Header.Set("X-Atlassian-Token", "no-check")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, "", err
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	closeErr := resp.Body.Close()
	if readErr != nil {
		return 0, nil, "", readErr
	}
	if closeErr != nil {
		return 0, nil, "", closeErr
	}
	if len(data) > maxResponseBytes {
		return 0, nil, "", fmt.Errorf("%w: more than %d bytes from %s", errResponseLimit, maxResponseBytes, req.URL.Path)
	}
	assert.That(resp.StatusCode >= 100, "HTTP status must be valid")
	return resp.StatusCode, data, resp.Header.Get("Retry-After"), nil
}

func (c *Client) computeDelay(attempt int, retryAfter string) time.Duration {
	assert.That(attempt >= 0 && attempt <= maxRetries, "retry attempt must stay bounded")
	if d, ok := parseRetryAfter(retryAfter, time.Now()); ok {
		assert.That(d > 0 && d <= maxRetryDelay, "Retry-After delay must respect bounds")
		return d
	}
	base := c.retryDelay << attempt
	jitter := time.Duration(rand.Int64N(int64(c.retryDelay)/2 + 1)) //nolint:gosec // retry jitter needs no secure random source
	d := min(base+jitter, maxRetryDelay)
	assert.That(d > 0 && d <= maxRetryDelay, "computed delay must stay within bounds")
	return d
}

// parseRetryAfter reads a Retry-After value in seconds or as an HTTP date.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	assert.That(len(v) < 1024, "Retry-After header must stay short")
	clean := strings.TrimSpace(v)
	if clean == "" {
		return 0, false
	}
	var d time.Duration
	if sec, err := strconv.Atoi(clean); err == nil {
		d = time.Duration(sec) * time.Second
	} else if at, err := http.ParseTime(clean); err == nil {
		d = at.Sub(now)
	}
	if d <= 0 {
		return 0, false
	}
	d = min(d, maxRetryDelay)
	assert.That(d <= maxRetryDelay, "retry delay must respect upper bound")
	return d, true
}

func waitRetry(ctx context.Context, d time.Duration) error {
	assert.That(ctx != nil, "context must not be nil")
	assert.That(d > 0, "retry delay must stay positive")
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func decodeAPIError(status int, body []byte) error {
	assert.That(status >= 0, "HTTP status must not be negative")
	apiErr := &APIError{StatusCode: status}
	if len(body) > 0 {
		if err := json.Unmarshal(body, apiErr); err != nil || (len(apiErr.ErrorMessages) == 0 && len(apiErr.Errors) == 0) {
			apiErr.RawBody = truncateUTF8(strings.TrimSpace(string(body)), maxErrorBody)
		}
	}
	assert.That(apiErr.StatusCode == status, "decoded APIError status must match")
	return apiErr
}

// truncateUTF8 cuts s to at most n bytes on a rune boundary.
func truncateUTF8(s string, n int) string {
	assert.That(n > 0, "truncation limit must be positive")
	if len(s) <= n {
		return s
	}
	cut := n
	for i := 0; i < utf8.UTFMax && cut > 0 && !utf8.RuneStart(s[cut]); i++ {
		cut--
	}
	assert.That(cut <= n, "cut must not exceed the limit")
	return s[:cut]
}
