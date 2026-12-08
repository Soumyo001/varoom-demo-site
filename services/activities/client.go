package activities

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"varoom/helpers"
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

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    helpers.NewClient(timeout),
	}
}

func (c *Client) Get(ctx context.Context, location string) (models.ActivitiesResponse, error) {
	var out models.ActivitiesResponse

	endpoint := c.baseURL + "/api/v1/get-activities/" + url.PathEscape(location)
	headers := map[string]string{"X-Api-Key": c.apiKey}

	status, body, err := helpers.HTTPGet(ctx, c.http, endpoint, headers)
	if err != nil {
		return out, classifyTransportError(err)
	}

	if status != http.StatusOK {
		var apiErr models.ErrorResponse
		_ = json.Unmarshal(body, &apiErr)
		return out, &APIError{StatusCode: status, Message: apiErr.Error}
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
