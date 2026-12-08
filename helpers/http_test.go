package helpers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient_OneClientPerTimeout(t *testing.T) {
	a := NewClient(3 * time.Second)
	b := NewClient(3 * time.Second)
	c := NewClient(7 * time.Second)

	if a != b {
		t.Error("same timeout should return the same client")
	}
	if a == c {
		t.Error("different timeouts should return different clients")
	}
	if a.Timeout != 3*time.Second || c.Timeout != 7*time.Second {
		t.Errorf("timeouts = %s, %s; want 3s, 7s", a.Timeout, c.Timeout)
	}
	if a.Transport != c.Transport {
		t.Error("all clients should share one transport")
	}
}

func TestHTTPGet_SendsHeadersAndReadsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "yes" || r.Header.Get("Accept") != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	status, body, err := HTTPGet(context.Background(), NewClient(time.Second), srv.URL, map[string]string{"X-Test": "yes"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != http.StatusTeapot || string(body) != `{"ok":true}` {
		t.Errorf("got %d %q, want 418 {\"ok\":true}", status, body)
	}
}

func TestHTTPGet_ClientTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()

	start := time.Now()
	_, _, err := HTTPGet(context.Background(), NewClient(100*time.Millisecond), srv.URL, nil)
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("timeout not applied: waited %s", elapsed)
	}
}
