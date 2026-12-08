package helpers

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/beego/beego/v2/core/logs"
)

const MaxBodyBytes = 5 << 20

var (
	transportOnce sync.Once
	transport     http.RoundTripper
)

var (
	clientsMu sync.Mutex
	clients   = map[time.Duration]*http.Client{}
)

type loggingTransport struct {
	next http.RoundTripper
}

func sharedTransport() http.RoundTripper {
	transportOnce.Do(func() {
		base := http.DefaultTransport.(*http.Transport).Clone()
		base.MaxIdleConns = 100
		base.MaxIdleConnsPerHost = 20
		base.IdleConnTimeout = 90 * time.Second

		transport = &loggingTransport{next: base}
	})
	return transport
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := t.next.RoundTrip(req)
	elapsed := time.Since(start).Round(time.Millisecond)

	if err != nil {
		logs.Warn("outgoing %s %s failed after %s: %v", req.Method, req.URL.Redacted(), elapsed, err)
		return nil, err
	}
	logs.Debug("outgoing %s %s -> %d (%s)", req.Method, req.URL.Redacted(), resp.StatusCode, elapsed)
	return resp, nil
}

func NewClient(timeout time.Duration) *http.Client {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	if c, ok := clients[timeout]; ok {
		return c
	}

	c := &http.Client{Timeout: timeout, Transport: sharedTransport()}
	clients[timeout] = c
	return c
}

func HTTPGet(ctx context.Context, client *http.Client, url string, headers map[string]string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, err
	}

	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBodyBytes))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}
