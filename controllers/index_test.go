package controllers

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"
)

type IndexSuite struct {
	suite.Suite
}

func TestIndexSuite(t *testing.T) {
	suite.Run(t, new(IndexSuite))
}

func (s *IndexSuite) SetupSuite() {
	startApp()
}

func (s *IndexSuite) TestHomePage() {
	rec := do(http.MethodGet, "/")

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), "<title>Find Activities and Things To Do | Varoom</title>")
	s.Contains(rec.Body.String(), `action="/search"`)
	s.Contains(rec.Body.String(), `value=""`, "search box starts empty")
}
