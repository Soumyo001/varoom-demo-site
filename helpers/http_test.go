package helpers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type HTTPSuite struct {
	suite.Suite
	server *httptest.Server
}

func TestHTTPSuit(t *testing.T) {
	suite.Run(t, new(HTTPSuite))
}

func (s *HTTPSuite) SetupTest() {
	mux := http.NewServeMux()

	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "yes" || r.Header.Get("Accept") != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte(`{"ok":true}`))
	})

	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Second):
		case <-r.Context().Done():
		}
	})

	s.server = httptest.NewServer(mux)
}

func (s *HTTPSuite) TearDownTest() {
	s.server.Close()
}

func (s *HTTPSuite) TestOneClientPerTimeout() {
	a := NewClient(3 * time.Second)
	b := NewClient(3 * time.Second)
	c := NewClient(7 * time.Second)

	s.Same(a, b)
	s.NotSame(a, c)
	s.Equal(3*time.Second, a.Timeout)
	s.Equal(7*time.Second, c.Timeout)
	s.Equal(a.Transport, c.Transport, "clients should share the transport")
}

func (s *HTTPSuite) TestGetSendsHeaders() {
	client := NewClient(time.Second)

	status, body, err := HTTPGet(context.Background(), client, s.server.URL+"/echo", map[string]string{"X-Test": "yes"})

	s.Require().NoError(err)
	s.Equal(http.StatusTeapot, status)
	s.JSONEq(`{"ok":true}`, string(body))
}

func (s *HTTPSuite) TestTimeout() {
	client := NewClient(100 * time.Millisecond)
	start := time.Now()

	_, _, err := HTTPGet(context.Background(), client, s.server.URL+"/slow", nil)

	s.Error(err)
	s.Less(time.Since(start), 500*time.Millisecond)
}
