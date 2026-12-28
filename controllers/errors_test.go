package controllers

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ErrorsSuite struct {
	suite.Suite
}

func TestErrorsSuite(t *testing.T) {
	suite.Run(t, new(ErrorsSuite))
}

func (s *ErrorsSuite) SetupSuite() {
	startApp()
}

func (s *ErrorsSuite) TestUnknownPage() {
	rec := do(http.MethodGet, "/nope")

	s.Equal(http.StatusNotFound, rec.Code)
	s.Contains(rec.Header().Get("Content-Type"), "text/html")
	s.Contains(rec.Body.String(), "Page not found")
	s.Contains(rec.Body.String(), `action="/search"`, "error page offers a new search")
}

func (s *ErrorsSuite) TestPostToPage() {
	rec := do(http.MethodPost, "/")

	s.Equal(http.StatusNotFound, rec.Code)
	s.Contains(rec.Body.String(), "Page not found")
}

func (s *ErrorsSuite) TestUnknownMethod() {
	rec := do("FOO", "/")

	s.Equal(http.StatusMethodNotAllowed, rec.Code)
	s.Contains(rec.Body.String(), "Method not allowed")
}

func (s *ErrorsSuite) TestUnknownAPIPath() {
	rec := do(http.MethodGet, "/api/v1/nope")

	s.Equal(http.StatusNotFound, rec.Code)
	s.Contains(rec.Header().Get("Content-Type"), "application/json")
	s.JSONEq(`{"error":"not found"}`, rec.Body.String())
}
