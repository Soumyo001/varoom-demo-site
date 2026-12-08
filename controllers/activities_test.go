package controllers

import (
	"testing"

	"varoom/models"
)

func TestCleanPath(t *testing.T) {
	cases := map[string]string{
		"destin":                 "destin",
		"usa/florida/destin":     "usa/florida/destin",
		" usa//florida/destin/ ": "usa/florida/destin",
		"/":                      "",
		"":                       "",
		"new york":               "new york",
	}
	for in, want := range cases {
		if got := cleanPath(in); got != want {
			t.Errorf("cleanPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildBreadcrumbs_UsesSlugURLs(t *testing.T) {
	crumbs := buildBreadcrumbs([]models.BreadcrumbItem{
		{Name: "USA", Slug: "usa"},
		{Name: "Florida", Slug: "usa/florida"},
		{Name: "Fort Walton Beach - Destin", Slug: "usa/florida/fort-walton-beach-destin"},
		{Name: "Destin", Slug: "usa/florida/destin"},
	})

	want := []string{
		"/activities/usa",
		"/activities/usa/florida",
		"/activities/usa/florida/fort-walton-beach-destin",
		"/activities/usa/florida/destin",
	}
	for i, c := range crumbs {
		if c.Href != want[i] {
			t.Errorf("crumb %d href = %q, want %q", i, c.Href, want[i])
		}
		if c.Current != (i == len(crumbs)-1) {
			t.Errorf("crumb %d Current = %v", i, c.Current)
		}
	}
}

func TestActivitiesHref_FallsBackToName(t *testing.T) {
	if got := activitiesHref("", "New York"); got != "/activities/New%20York" {
		t.Errorf("got %q, want /activities/New%%20York", got)
	}
}

func TestActivitiesPath(t *testing.T) {
	cases := map[string]string{
		"/activities":                     "",
		"/activities/":                    "",
		"/activities/destin":              "destin",
		"/activities/new york":            "new york",
		"/activities/usa/florida/destin":  "usa/florida/destin",
		"/activities/usa/florida/destin/": "usa/florida/destin",
	}
	for in, want := range cases {
		if got := activitiesPath(in); got != want {
			t.Errorf("activitiesPath(%q) = %q, want %q", in, got, want)
		}
	}
}
