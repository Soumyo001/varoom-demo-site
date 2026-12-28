package controllers

import (
	"testing"
	"varoom/models"

	"github.com/stretchr/testify/suite"
)

type ActivitiesSuite struct {
	suite.Suite
}

func TestActivitiesSuite(t *testing.T) {
	suite.Run(t, new(ActivitiesSuite))
}

func (s *ActivitiesSuite) TestCleanPath() {
	cases := map[string]string{
		"destin":                 "destin",
		"usa/florida/destin":     "usa/florida/destin",
		" usa//florida/destin/ ": "usa/florida/destin",
		"/":                      "",
		"":                       "",
		"new york":               "new york",
	}
	for in, want := range cases {
		s.Equal(want, cleanPath(in), "cleanPath(%q)", in)
	}
}

func (s *ActivitiesSuite) TestActivitiesPath() {
	cases := map[string]string{
		"/activities":                     "",
		"/activities/":                    "",
		"/activities/destin":              "destin",
		"/activities/new york":            "new york",
		"/activities/usa/florida/destin":  "usa/florida/destin",
		"/activities/usa/florida/destin/": "usa/florida/destin",
	}

	for in, want := range cases {
		s.Equal(want, activitiesPath(in), "activitiesPath(%q)", in)
	}
}

func (s *ActivitiesSuite) TestBreadcrumbLinks() {
	crumbs := buildBreadcrumbs([]models.BreadcrumbItem{
		{Name: "USA", Slug: "usa"},
		{Name: "Florida", Slug: "usa/florida"},
		{Name: "Fort Walton Beach - Destin", Slug: "usa/florida/fort-walton-beach-destin"},
		{Name: "Destin", Slug: "usa/florida/destin"},
	})

	s.Require().Len(crumbs, 4)

	var hrefs []string
	for _, c := range crumbs {
		hrefs = append(hrefs, c.Href)
	}
	s.Equal([]string{
		"/activities/usa",
		"/activities/usa/florida",
		"/activities/usa/florida/fort-walton-beach-destin",
		"/activities/usa/florida/destin",
	}, hrefs)

	s.True(crumbs[3].Current, "last crumb is the current page")
	s.False(crumbs[0].Current)
	s.False(crumbs[2].Current)
}

func (s *ActivitiesSuite) TestHrefWithoutSlug() {
	s.Equal("/activities/New%20York", activitiesHref("", "New York"))
}
