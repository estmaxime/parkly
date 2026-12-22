package expo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/observability"

	appdto "github.com/estmaxime/parkly/services/notification/internal/service/dto"
	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
)

const (
	defaultEndpoint   = "https://exp.host/--/api/v2/push/send"
	defaultTimeout    = 10 * time.Second
	defaultMaxRetries = 3
	maxBatchSize      = 100
	maxResponseBytes  = 1 << 20
	backoffBase       = 500 * time.Millisecond
)

// Client sends pushes through the Expo push API, in batches of up to 100,
// retrying rate limits, server errors and network errors with backoff.
type Client struct {
	endpoint    string
	accessToken string
	maxRetries  int
	httpClient  *http.Client
	l           *zap.Logger
}

type pushResponse struct {
	Data   []pushTicket `json:"data"`
	Errors []pushError  `json:"errors"`
}

type pushTicket struct {
	Status  string            `json:"status"`
	ID      string            `json:"id,omitempty"`
	Message string            `json:"message,omitempty"`
	Details map[string]string `json:"details,omitempty"`
}

type pushError struct {
	Code    string         `json:"code,omitempty"`
	Message string         `json:"message,omitempty"`
	Details map[string]any `json:"details,omitempty"`
}

// RequestError is a push request Expo rejected, as a whole.
type RequestError struct {
	StatusCode int
	Body       string
	Errors     []pushError
}

// NetworkError is a push request that never got an answer from Expo.
type NetworkError struct {
	Err error
}

// Error implements error.
func (e *NetworkError) Error() string {
	return fmt.Sprintf("expo push network error: %v", e.Err)
}

// Unwrap returns the transport error.
func (e *NetworkError) Unwrap() error {
	return e.Err
}

// Error implements error.
func (e *RequestError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("expo push request failed with status %d: %s", e.StatusCode, e.Errors[0].Message)
	}

	// Not the body: this ends up in logs, and the body can be a whole page or name devices.
	return fmt.Sprintf("expo push request failed with status %d", e.StatusCode)
}

// Is makes the error errs.ErrorPushRejected when Expo will never take these messages, such as
// devices that belong to another app. A wrong access token isn't that: it can be fixed.
func (e *RequestError) Is(target error) bool {
	if target != errs.ErrorPushRejected {
		return false
	}

	return !isRetryable(e) && e.StatusCode != http.StatusUnauthorized && e.StatusCode != http.StatusForbidden
}

// NewClient returns a Client; zero values in cfg take the defaults, and a nil logger discards logs.
func NewClient(cfg *Config, l *zap.Logger) *Client {
	if l == nil {
		l = zap.NewNop()
	}

	endpoint := defaultEndpoint
	if cfg != nil && strings.TrimSpace(cfg.Endpoint) != "" {
		endpoint = strings.TrimSpace(cfg.Endpoint)
	}

	timeout := defaultTimeout
	if cfg != nil && cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}

	maxRetries := defaultMaxRetries
	if cfg != nil && cfg.MaxRetries > 0 {
		maxRetries = cfg.MaxRetries
	}

	accessToken := ""
	if cfg != nil {
		accessToken = strings.TrimSpace(cfg.AccessToken)
	}

	return &Client{
		endpoint:    endpoint,
		accessToken: accessToken,
		maxRetries:  maxRetries,
		httpClient: &http.Client{
			Transport: observability.ExternalTransport(nil),
			Timeout:   timeout,
		},
		l: l,
	}
}

// SendPush sends messages and returns one ticket per message, in order. On an
// error it returns the tickets of the batches already sent.
func (c *Client) SendPush(ctx context.Context, messages []appdto.PushMessage) ([]appdto.PushTicket, error) {
	if len(messages) == 0 {
		return nil, nil
	}

	tickets := make([]appdto.PushTicket, 0, len(messages))
	for start := 0; start < len(messages); start += maxBatchSize {
		end := start + maxBatchSize
		if end > len(messages) {
			end = len(messages)
		}

		chunkTickets, err := c.sendChunk(ctx, messages[start:end])
		if err != nil {
			return tickets, err
		}

		tickets = append(tickets, chunkTickets...)
	}

	return tickets, nil
}

func (c *Client) sendChunk(ctx context.Context, messages []appdto.PushMessage) ([]appdto.PushTicket, error) {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		tickets, err := c.doSend(ctx, messages)
		if err == nil {
			return tickets, nil
		}

		lastErr = err
		if !isRetryable(err) || attempt == c.maxRetries {
			break
		}

		if waitErr := sleepBackoff(ctx, attempt); waitErr != nil {
			return nil, waitErr
		}
	}

	return nil, lastErr
}

func (c *Client) doSend(ctx context.Context, messages []appdto.PushMessage) ([]appdto.PushTicket, error) {
	body, err := json.Marshal(messages)
	if err != nil {
		return nil, fmt.Errorf("marshal expo push messages: %w", err)
	}

	resp, err := c.post(ctx, body)
	if err != nil {
		return nil, err
	}

	status, respBody := resp.status, resp.body
	ok := status >= http.StatusOK && status < http.StatusMultipleChoices

	var parsed pushResponse
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &parsed); err != nil && ok {
			return nil, fmt.Errorf("decode expo push response: %w", err)
		}
	}

	if !ok || len(parsed.Errors) > 0 {
		return nil, &RequestError{
			StatusCode: status,
			Body:       strings.TrimSpace(string(respBody)),
			Errors:     parsed.Errors,
		}
	}

	tickets := make([]appdto.PushTicket, 0, len(parsed.Data))
	for _, ticket := range parsed.Data {
		tickets = append(tickets, appdto.PushTicket{
			Status:  ticket.Status,
			ID:      ticket.ID,
			Message: ticket.Message,
			Error:   ticket.Details["error"],
		})
	}

	return tickets, nil
}

// rawResponse is Expo's status and at most maxResponseBytes of its body.
type rawResponse struct {
	status int
	body   []byte
}

// post sends body to Expo.
func (c *Client) post(ctx context.Context, body []byte) (rawResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return rawResponse{}, fmt.Errorf("create expo push request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return rawResponse{}, &NetworkError{Err: err}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return rawResponse{}, &NetworkError{Err: err}
	}

	return rawResponse{status: resp.StatusCode, body: respBody}, nil
}

func isRetryable(err error) bool {
	var (
		reqErr     *RequestError
		networkErr *NetworkError
	)

	if err == nil {
		return false
	}

	if errors.As(err, &reqErr) {
		return reqErr.StatusCode == http.StatusTooManyRequests || reqErr.StatusCode >= http.StatusInternalServerError
	}

	return errors.As(err, &networkErr)
}

func sleepBackoff(ctx context.Context, attempt int) error {
	delay := backoffBase
	for range attempt {
		delay *= 2
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
