package travelapi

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
	ErrLocationNotFound = errors.New("location not found")
	ErrNoActivities     = errors.New("no activities found for this location")
	ErrTimeout          = errors.New("travel api timed out")
	ErrUpstream         = errors.New("travel api request failed")
	ErrInvalidResponse  = errors.New("travel api returned invalid JSON")
)

type StatusError struct {
	Endpoint   string
	StatusCode int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s: %s responded with HTTP %d", ErrUpstream, e.Endpoint, e.StatusCode)
}

func (e *StatusError) Unwrap() error { return ErrUpstream }

const maxBodyBytes = 5 << 20 // 5 MiB

type Client struct {
	baseURL string
	origin  string
	http    *http.Client
}

func NewClient(baseURL, origin string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		origin:  origin,
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) LookupLocation(ctx context.Context, keyword string) (string, error) {
	endpoint := c.baseURL + "/location?" + url.Values{"keyword": {keyword}}.Encode()

	var loc models.LocationResponse
	if err := c.getJSON(ctx, endpoint, nil, &loc); err != nil {
		var se *StatusError
		if errors.As(err, &se) && se.StatusCode == http.StatusNotFound {
			return "", fmt.Errorf("%w: %q", ErrLocationNotFound, keyword)
		}
		return "", err
	}

	slug := loc.ResolvedSlug()
	if slug == "" {
		return "", fmt.Errorf("%w: %q", ErrLocationNotFound, keyword)
	}
	return slug, nil
}

func (c *Client) GetCategory(ctx context.Context, slug string) (models.CategoryResponse, error) {
	endpoint := c.baseURL + "/category/details/" + url.PathEscape(ToCategorySlug(slug)) + "?items=1"
	headers := map[string]string{"Origin": c.origin}

	var cat models.CategoryResponse
	if err := c.getJSON(ctx, endpoint, headers, &cat); err != nil {
		var se *StatusError
		if errors.As(err, &se) && se.StatusCode == http.StatusNotFound {
			return models.CategoryResponse{}, fmt.Errorf("%w: %q", ErrNoActivities, slug)
		}
		return models.CategoryResponse{}, err
	}
	return cat, nil
}

func ToCategorySlug(slug string) string {
	return strings.ReplaceAll(slug, "/", ":")
}

func (c *Client) getJSON(ctx context.Context, endpoint string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("%w: building request: %v", ErrUpstream, err)
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return classifyTransportError(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return classifyTransportError(err)
	}

	if resp.StatusCode != http.StatusOK {
		return &StatusError{Endpoint: req.URL.Path, StatusCode: resp.StatusCode}
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}
	return nil
}

func classifyTransportError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return fmt.Errorf("%w: %v", ErrUpstream, err)
}
