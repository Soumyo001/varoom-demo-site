package controllers

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type SearchSuite struct {
	suite.Suite
}

func TestSearchSuite(t *testing.T) {
	suite.Run(t, new(SearchSuite))
}

func (s *SearchSuite) SetupSuite() {
	startApp()
}

func (s *SearchSuite) TestRedirectsToActivities() {
	rec := do(http.MethodGet, "/search?location=destin")

	s.Equal(http.StatusFound, rec.Code)
	s.Equal("/activities/destin", rec.Header().Get("Location"))
}

func (s *SearchSuite) TestEscapesSpaces() {
	rec := do(http.MethodGet, "/search?location=new+york")

	s.Equal(http.StatusFound, rec.Code)
	s.Equal("/activities/new%20york", rec.Header().Get("Location"))
}

func (s *SearchSuite) TestTrimsSpaces() {
	rec := do(http.MethodGet, "/search?location=++destin++")

	s.Equal("/activities/destin", rec.Header().Get("Location"))
}

func (s *SearchSuite) TestEmptySearch() {
	rec := do(http.MethodGet, "/search?location=")

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Contains(rec.Body.String(), "Please enter a destination")
	s.Empty(rec.Header().Get("Location"))
}

func (s *SearchSuite) TestTooLong() {
	rec := do(http.MethodGet, "/search?location="+strings.Repeat("a", maxLocationLength+1))

	s.Equal(http.StatusBadRequest, rec.Code)
	s.Contains(rec.Body.String(), "too long")
}
