package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"varoom/models"
	"varoom/services/activities"
	"varoom/services/travelapi"

	"github.com/beego/beego/v2/core/logs"
)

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

type ActivitiesController struct {
	BaseController
}

func (c *ActivitiesController) Get() {
	path := activitiesPath(c.Ctx.Request.URL.Path)
	if msg := validateLocation(path); msg != "" {
		c.renderError(http.StatusBadRequest, "Please enter a destination", msg, path)
		return
	}

	location := travelapi.ToCategorySlug(path)

	ctx := c.Ctx.Request.Context()
	ch := make(chan asyncResult[models.ActivitiesResponse], 1)

	go func() {
		data, err := activitiesSource.Get(ctx, location)
		ch <- asyncResult[models.ActivitiesResponse]{data: data, err: err}
	}()

	data, err := await(ctx, ch)
	if err != nil {
		status, title, message := pageError(err, path)
		logs.Error("activities page %q -> %d: %v", path, status, err)
		c.renderError(status, title, message, path)
		return
	}

	c.Data["Title"] = "Activities and Things To Do in " + data.LocationName
	c.Data["Location"] = path
	c.Data["LocationName"] = data.LocationName
	c.Data["FullName"] = data.FullName
	c.Data["LocationPhrase"] = locationPhrase(data.LocationName)
	c.Data["RegionPhrase"] = regionPhrase(data.LocationName, data.Breadcrumbs)
	c.Data["Breadcrumbs"] = buildBreadcrumbs(data.Breadcrumbs)
	c.Data["ActivityCount"] = data.ActivityCount
	c.Data["TotalResults"] = data.TotalResults
	c.Data["AverageRating"] = data.AverageRating
	c.Data["Activities"] = data.Activities

	c.render(http.StatusOK, "pages/activities.tpl")
}

func buildBreadcrumbs(items []models.BreadcrumbItem) []crumbLink {
	crumbs := make([]crumbLink, 0, len(items))
	for i, item := range items {
		crumbs = append(crumbs, crumbLink{
			Name:    item.Name,
			Href:    activitiesHref(item.Slug, item.Name),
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

func activitiesHref(slug, name string) string {
	path := cleanPath(slug)
	if path == "" {
		return "/activities/" + url.PathEscape(name)
	}
	segments := strings.Split(path, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return "/activities/" + strings.Join(segments, "/")
}

func activitiesPath(urlPath string) string {
	return cleanPath(strings.TrimPrefix(urlPath, "/activities"))
}

func cleanPath(raw string) string {
	var segments []string
	for _, s := range strings.Split(raw, "/") {
		if s = strings.TrimSpace(s); s != "" {
			segments = append(segments, s)
		}
	}
	return strings.Join(segments, "/")
}
