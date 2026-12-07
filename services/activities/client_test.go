package activities

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeOwnAPI stands in for our own /api/v1/get-activities endpoint.
func fakeOwnAPI(t *testing.T, status int, body string, delay time.Duration) (*httptest.Server, *http.Request) {
	t.Helper()
	got := &http.Request{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = *r.Clone(context.Background())
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func TestGet_SuccessSendsKeyAndDecodes(t *testing.T) {
	body := `{"location":"new york","locationName":"New York","activities":[{"id":"1","name":"Cabin","price":99.5}]}`
	srv, got := fakeOwnAPI(t, http.StatusOK, body, 0)
	c := NewClient(srv.URL+"/", "secret-key", 2*time.Second)

	res, err := c.Get(context.Background(), "new york")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Header.Get("X-Api-Key") != "secret-key" {
		t.Errorf("X-Api-Key header = %q, want secret-key", got.Header.Get("X-Api-Key"))
	}
	if got.URL.EscapedPath() != "/api/v1/get-activities/new%20york" {
		t.Errorf("path = %q, want escaped location", got.URL.EscapedPath())
	}
	if res.LocationName != "New York" || len(res.Activities) != 1 || res.Activities[0].Price != 99.5 {
		t.Errorf("unexpected decode result: %+v", res)
	}
}

func TestGet_APIErrorKeepsStatusAndMessage(t *testing.T) {
	cases := []struct {
		status int
		body   string
		msg    string
	}{
		{http.StatusNotFound, `{"error":"location not found"}`, "location not found"},
		{http.StatusGatewayTimeout, `{"error":"travel service timed out"}`, "travel service timed out"},
		{http.StatusBadGateway, `{"error":"travel service is unavailable"}`, "travel service is unavailable"},
		{http.StatusNotFound, `<html>Not Found</html>`, ""}, // non-JSON error body
	}
	for _, tc := range cases {
		srv, _ := fakeOwnAPI(t, tc.status, tc.body, 0)
		c := NewClient(srv.URL, "k", time.Second)

		_, err := c.Get(context.Background(), "x")
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Message != tc.msg {
			t.Errorf("status %d: got %v, want APIError{%d, %q}", tc.status, err, tc.status, tc.msg)
		}
	}
}

func TestGet_InvalidJSON(t *testing.T) {
	srv, _ := fakeOwnAPI(t, http.StatusOK, `{"activities":`, 0)
	c := NewClient(srv.URL, "k", time.Second)

	if _, err := c.Get(context.Background(), "x"); !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("got %v, want ErrInvalidResponse", err)
	}
}

func TestGet_Timeout(t *testing.T) {
	srv, _ := fakeOwnAPI(t, http.StatusOK, `{}`, 500*time.Millisecond)
	c := NewClient(srv.URL, "k", 100*time.Millisecond)

	if _, err := c.Get(context.Background(), "x"); !errors.Is(err, ErrTimeout) {
		t.Fatalf("got %v, want ErrTimeout", err)
	}
}

func TestGet_Unreachable(t *testing.T) {
	srv, _ := fakeOwnAPI(t, http.StatusOK, `{}`, 0)
	url := srv.URL
	srv.Close() // nothing is listening any more

	c := NewClient(url, "k", time.Second)
	if _, err := c.Get(context.Background(), "x"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v, want ErrUnavailable", err)
	}
}

func TestGet_ParentCancelStopsCall(t *testing.T) {
	srv, _ := fakeOwnAPI(t, http.StatusOK, `{}`, 2*time.Second)
	c := NewClient(srv.URL, "k", 5*time.Second)

	// Simulates the browser closing the tab 50ms into the request.
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)

	start := time.Now()
	_, err := c.Get(ctx, "x")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v, want ErrUnavailable", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Get ignored the parent cancellation and waited %s", elapsed)
	}
}
