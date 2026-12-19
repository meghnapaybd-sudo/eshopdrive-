// Package ecomdrive is a server-side client for the EcomDrive External API
// (https://portal.ecomdrivebd.com/api/external), plus an in-process mock of
// that API and the webhook signature verifier.
//
// Auth on every request: header X-API-Key plus query businessId. The key is
// a server-side secret — never send it to a browser or mobile client.
package ecomdrive

import (
	"bytes"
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

const DefaultBaseURL = "https://portal.ecomdrivebd.com/api/external"

// APIError is a non-2xx / success:false response. The docs use two error
// envelope shapes — flat {error:"msg", code:"X"} and nested
// {error:{code,message,sku}} — both are normalised into this type.
type APIError struct {
	Status  int
	Code    string
	Message string
	SKU     string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("ecomdrive %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("ecomdrive %d: %s", e.Status, e.Message)
}

type Client struct {
	BaseURL    string
	APIKey     string
	BusinessID string
	HTTP       *http.Client
	// MaxRetries applies to 429/503 (rate limit / busy). Retry-After is honoured.
	MaxRetries int
	// Sleep is injectable for tests.
	Sleep func(time.Duration)
}

func New(baseURL, apiKey, businessID string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		APIKey:     apiKey,
		BusinessID: businessID,
		HTTP:       &http.Client{Timeout: 30 * time.Second},
		MaxRetries: 3,
		Sleep:      time.Sleep,
	}
}

type envelope struct {
	Success   bool            `json:"success"`
	Data      json.RawMessage `json:"data"`
	Error     json.RawMessage `json:"error"`
	Code      string          `json:"code"`
	RequestID string          `json:"requestId"`
	Timestamp string          `json:"timestamp"`
}

// Result carries the raw data payload plus response metadata some callers need.
type Result struct {
	Data             json.RawMessage
	Status           int
	RequestID        string
	IdempotentReplay bool
}

// Do performs one API call (with 429/503 retries) and returns the envelope's
// data. idempotencyKey may be "" — when set it is sent as X-Idempotency-Key.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any, idempotencyKey string) (*Result, error) {
	if query == nil {
		query = url.Values{}
	}
	if c.BusinessID != "" {
		query.Set("businessId", c.BusinessID)
	}
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = b
	}
	u := c.BaseURL + path
	if enc := query.Encode(); enc != "" {
		u += "?" + enc
	}

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, reader)
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-API-Key", c.APIKey)
		req.Header.Set("Accept", "application/json")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if idempotencyKey != "" {
			req.Header.Set("X-Idempotency-Key", idempotencyKey)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable) && attempt < c.MaxRetries {
			lastErr = parseError(resp.StatusCode, raw)
			c.Sleep(retryDelay(resp.Header.Get("Retry-After"), attempt))
			continue
		}

		var env envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, &APIError{Status: resp.StatusCode, Message: "non-JSON response: " + truncate(string(raw), 200)}
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 || !env.Success {
			return nil, parseError(resp.StatusCode, raw)
		}
		return &Result{
			Data:             env.Data,
			Status:           resp.StatusCode,
			RequestID:        env.RequestID,
			IdempotentReplay: strings.EqualFold(resp.Header.Get("Idempotent-Replayed"), "true"),
		}, nil
	}
	return nil, lastErr
}

func retryDelay(retryAfter string, attempt int) time.Duration {
	if secs, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && secs >= 0 {
		if secs > 30 {
			secs = 30
		}
		return time.Duration(secs) * time.Second
	}
	// 1s, 2s, 4s … capped.
	d := time.Second << attempt
	if d > 8*time.Second {
		d = 8 * time.Second
	}
	return d
}

func parseError(status int, raw []byte) *APIError {
	var env envelope
	_ = json.Unmarshal(raw, &env)
	ae := &APIError{Status: status, Code: env.Code}
	if len(env.Error) > 0 {
		var msg string
		if err := json.Unmarshal(env.Error, &msg); err == nil {
			ae.Message = msg
		} else {
			var obj struct {
				Code    string `json:"code"`
				Message string `json:"message"`
				SKU     string `json:"sku"`
			}
			if err := json.Unmarshal(env.Error, &obj); err == nil {
				ae.Message = obj.Message
				ae.SKU = obj.SKU
				if ae.Code == "" {
					ae.Code = obj.Code
				}
			}
		}
	}
	if ae.Message == "" {
		ae.Message = truncate(string(raw), 200)
	}
	return ae
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func decode[T any](res *Result, err error) (T, error) {
	var out T
	if err != nil {
		return out, err
	}
	if len(res.Data) > 0 {
		if err := json.Unmarshal(res.Data, &out); err != nil {
			return out, fmt.Errorf("decode response: %w", err)
		}
	}
	return out, nil
}
