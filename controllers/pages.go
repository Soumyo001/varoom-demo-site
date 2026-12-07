package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"

	"varoom/models"
	"varoom/services/activities"
)

const maxLocationLength = 100

type ActivitiesSource interface {
	Get(ctx context.Context, location string) (models.ActivitiesResponse, error)
}

var activitiesSource ActivitiesSource

func SetActivitiesSource(s ActivitiesSource) {
	activitiesSource = s
}

type crumbLink struct {
	Name    string
	Href    string
	Current bool
}

var namesWithArticle = map[string]bool{
	"usa": true, "united states": true, "uk": true, "united kingdom": true,
	"uae": true, "united arab emirates": true, "netherlands": true,
	"philippines": true, "bahamas": true, "maldives": true,
	"czech republic": true, "dominican republic": true,
}

type PagesController struct {
	beego.Controller
}

func (c *PagesController) Prepare() {
	c.Layout = "layout.tpl"
}

func (c *PagesController) Home() {
	c.Data["Title"] = "Find Activities and Things To Do"
	c.render(http.StatusOK, "home.tpl")
}

func (c *PagesController) Search() {
	location := strings.TrimSpace(c.GetString("location"))

	if msg := validateLocation(location); msg != "" {
		c.renderError(http.StatusBadRequest, "Please enter a destination", msg, location)
		return
	}

	c.Redirect("/activities/"+url.PathEscape(location), http.StatusFound)
}

func (c *PagesController) Activities() {
	location := strings.TrimSpace(c.Ctx.Input.Param(":location"))

	if msg := validateLocation(location); msg != "" {
		c.renderError(http.StatusBadRequest, "Please enter a destination", msg, location)
		return
	}

	result, err := activitiesSource.Get(c.Ctx.Request.Context(), location)
	if err != nil {
		status, title, message := pageError(err, location)
		logs.Error("activities page %q -> %d: %v", location, status, err)
		c.renderError(status, title, message, location)
		return
	}

	c.Data["Title"] = "Activities and Things To Do in " + result.LocationName
	c.Data["Location"] = location
	c.Data["LocationName"] = result.LocationName
	c.Data["FullName"] = result.FullName
	c.Data["LocationPhrase"] = locationPhrase(result.LocationName)
	c.Data["RegionPhrase"] = regionPhrase(result.LocationName, result.Breadcrumbs)
	c.Data["Breadcrumbs"] = buildBreadcrumbs(result.Breadcrumbs)
	c.Data["ActivityCount"] = result.ActivityCount
	c.Data["TotalResults"] = result.TotalResults
	c.Data["AverageRating"] = result.AverageRating
	c.Data["Activities"] = result.Activities

	c.render(http.StatusOK, "activities.tpl")
}

func buildBreadcrumbs(items []models.BreadcrumbItem) []crumbLink {
	crumbs := make([]crumbLink, 0, len(items))
	for i, item := range items {
		crumbs = append(crumbs, crumbLink{
			Name:    item.Name,
			Href:    "/activities/" + url.PathEscape(item.Name),
			Current: i == len(items)-1,
		})
	}
	return crumbs
}

func locationPhrase(name string) string {
	if namesWithArticle[strings.ToLower(name)] {
		return "the " + name
	}
	return name
}

func regionPhrase(name string, crumbs []models.BreadcrumbItem) string {
	if len(crumbs) >= 3 {
		return name + ", " + crumbs[1].Name
	}
	return locationPhrase(name)
}

func validateLocation(location string) string {
	switch {
	case location == "":
		return "Type a city, region or country in the search box to see activities."
	case utf8.RuneCountInString(location) > maxLocationLength:
		return fmt.Sprintf("That destination is too long. Please use at most %d characters.", maxLocationLength)
	default:
		return ""
	}
}

func pageError(err error, location string) (int, string, string) {
	var apiErr *activities.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusNotFound:
			return http.StatusNotFound, "No activities found",
				fmt.Sprintf("We couldn't find any activities for \"%s\". Check the spelling or try another destination.", location)
		case http.StatusBadRequest:
			return http.StatusBadRequest, "Please enter a destination",
				"Type a city, region or country in the search box to see activities."
		case http.StatusGatewayTimeout:
			return http.StatusGatewayTimeout, "This is taking longer than usual",
				"Our travel partner didn't respond in time. Please try again in a moment."
		case http.StatusUnauthorized:
			return http.StatusInternalServerError, "Something went wrong on our side",
				"We couldn't load activities right now. Please try again later."
		default:
			return http.StatusBadGateway, "Activities are temporarily unavailable",
				"We couldn't load activities right now. Please try again shortly."
		}
	}

	if errors.Is(err, activities.ErrTimeout) {
		return http.StatusGatewayTimeout, "This is taking longer than usual",
			"Our travel partner didn't respond in time. Please try again in a moment."
	}

	return http.StatusBadGateway, "Activities are temporarily unavailable",
		"We couldn't load activities right now. Please try again shortly."
}

func (c *PagesController) renderError(status int, title, message, location string) {
	c.Data["Title"] = title
	c.Data["ErrorTitle"] = title
	c.Data["ErrorMessage"] = message
	c.Data["Location"] = location
	c.render(status, "error.tpl")
}

func (c *PagesController) render(status int, tpl string) {
	c.TplName = tpl
	c.Ctx.Output.SetStatus(status)
	if err := c.Render(); err != nil {
		logs.Error("rendering %s: %v", tpl, err)
	}
}
