package controllers

import (
	"net/http"
	"net/url"
	"strings"
)

type SearchController struct {
	BaseController
}

func (c *SearchController) Get() {
	location := strings.TrimSpace(c.GetString("location"))

	if msg := validateLocation(location); msg != "" {
		c.renderError(http.StatusBadRequest, "Please enter a destination", msg, location)
		return
	}

	c.Redirect("/activities/"+url.PathEscape(location), http.StatusFound)
}
