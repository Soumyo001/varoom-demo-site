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
	timeout time.Duration
	http    *http.Client
}

func NewClient(baseURL, origin string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		origin:  origin,
		timeout: timeout,
		http:    &http.Client{Timeout: timeout},
	}
}

type callResult[T any] struct {
	data T
	err  error
}

func fetchAsync[T any](ctx context.Context, c *Client, endpoint string, headers map[string]string) <-chan callResult[T] {
	ch := make(chan callResult[T], 1)
	go func() {
		var out T
		err := c.getJSON(ctx, endpoint, headers, &out)
		ch <- callResult[T]{data: out, err: err}
	}()
	return ch
}

func await[T any](ctx context.Context, ch <-chan callResult[T]) (T, error) {
	select {
	case r := <-ch:
		return r.data, r.err
	case <-ctx.Done():
		var zero T
		return zero, classifyTransportError(ctx.Err())
	}
}

func (c *Client) GetActivities(ctx context.Context, location string) (models.ActivitiesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	locURL := c.baseURL + "/location?" + url.Values{"keyword": {location}}.Encode()

	loc, err := await(ctx, fetchAsync[models.LocationResponse](ctx, c, locURL, nil))
	if err != nil {
		var se *StatusError
		if errors.As(err, &se) && se.StatusCode == http.StatusNotFound {
			return models.ActivitiesResponse{}, fmt.Errorf("%w: %q", ErrLocationNotFound, location)
		}
		return models.ActivitiesResponse{}, err
	}

	slug := loc.ResolvedSlug()
	if slug == "" {
		return models.ActivitiesResponse{}, fmt.Errorf("%w: %q", ErrLocationNotFound, location)
	}

	categorySlug := ToCategorySlug(slug)

	catURL := c.baseURL + "/category/details/" + url.PathEscape(categorySlug) + "?items=1"
	headers := map[string]string{"Origin": c.origin}

	cat, err := await(ctx, fetchAsync[models.CategoryResponse](ctx, c, catURL, headers))
	if err != nil {
		var se *StatusError
		if errors.As(err, &se) && se.StatusCode == http.StatusNotFound {
			return models.ActivitiesResponse{}, fmt.Errorf("%w: %q", ErrNoActivities, location)
		}
		return models.ActivitiesResponse{}, err
	}

	result := models.NewActivitiesResponse(location, cat)
	if len(result.Activities) == 0 {
		return models.ActivitiesResponse{}, fmt.Errorf("%w: %q", ErrNoActivities, location)
	}
	return result, nil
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
