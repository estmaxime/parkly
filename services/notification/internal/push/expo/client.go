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

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"go.uber.org/zap"
)

const (
	defaultEndpoint   = "https://exp.host/--/api/v2/push/send"
	defaultTimeout    = 10 * time.Second
	defaultMaxRetries = 3
	maxBatchSize      = 100
)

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

type RequestError struct {
	StatusCode int
	Body       string
	Errors     []pushError
}

type NetworkError struct {
	Err error
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("expo push network error: %v", e.Err)
}

func (e *NetworkError) Unwrap() error {
	return e.Err
}

func (e *RequestError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("expo push request failed with status %d: %s", e.StatusCode, e.Errors[0].Message)
	}
	return fmt.Sprintf("expo push request failed with status %d: %s", e.StatusCode, e.Body)
}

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
			Timeout: timeout,
		},
		l: l,
	}
}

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

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create expo push request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, &NetworkError{Err: err}
	}

	var parsed pushResponse
	if len(respBody) > 0 {
		if err = json.Unmarshal(respBody, &parsed); err != nil && resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
			return nil, fmt.Errorf("decode expo push response: %w", err)
		}
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, &RequestError{
			StatusCode: resp.StatusCode,
			Body:       strings.TrimSpace(string(respBody)),
			Errors:     parsed.Errors,
		}
	}
	if len(parsed.Errors) > 0 {
		return nil, &RequestError{
			StatusCode: resp.StatusCode,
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

func isRetryable(err error) bool {
	var reqErr *RequestError
	var networkErr *NetworkError
	if err == nil {
		return false
	}
	if errors.As(err, &reqErr) {
		return reqErr.StatusCode == http.StatusTooManyRequests || reqErr.StatusCode >= http.StatusInternalServerError
	}
	return errors.As(err, &networkErr)
}

func sleepBackoff(ctx context.Context, attempt int) error {
	delay := 500 * time.Millisecond
	for i := 0; i < attempt; i++ {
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
