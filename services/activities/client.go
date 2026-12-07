package activities

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"varoom/models"
)

var (
	ErrTimeout         = errors.New("internal activities API timed out")
	ErrUnavailable     = errors.New("internal activities API unreachable")
	ErrInvalidResponse = errors.New("internal activities API returned invalid JSON")
)

const maxBodyBytes = 5 << 20

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("internal activities API responded with HTTP %d: %s", e.StatusCode, e.Message)
}

type result struct {
	data models.ActivitiesResponse
	err  error
}

type Client struct {
	baseURL string
	apiKey  string
	timeout time.Duration
	http    *http.Client
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		timeout: timeout,
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) Get(ctx context.Context, location string) (models.ActivitiesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	ch := make(chan result, 1)
	go func() {
		data, err := c.fetch(ctx, location)
		ch <- result{data: data, err: err}
	}()

	select {
	case r := <-ch:
		return r.data, r.err
	case <-ctx.Done():
		return models.ActivitiesResponse{}, classifyTransportError(ctx.Err())
	}
}

func (c *Client) fetch(ctx context.Context, location string) (models.ActivitiesResponse, error) {
	var out models.ActivitiesResponse

	endpoint := c.baseURL + "/api/v1/get-activities/" + url.PathEscape(location)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return out, fmt.Errorf("%w: building request: %v", ErrUnavailable, err)
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return out, classifyTransportError(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return out, classifyTransportError(err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr models.ErrorResponse
		_ = json.Unmarshal(body, &apiErr)
		return out, &APIError{StatusCode: resp.StatusCode, Message: apiErr.Error}
	}

	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}

	return out, nil
}

func classifyTransportError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	var netError net.Error
	if errors.As(err, &netError) && netError.Timeout() {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}
