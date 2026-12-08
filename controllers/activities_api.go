package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"varoom/models"
	"varoom/services/travelapi"

	"github.com/beego/beego/v2/core/logs"
)

type ActivitiesFetcher interface {
	LookupLocation(ctx context.Context, keyword string) (string, error)
	GetCategory(ctx context.Context, slug string) (models.CategoryResponse, error)
}

type ActivitiesAPIController struct {
	BaseController
}

var activitiesFetcher ActivitiesFetcher

func SetActivitiesFetcher(f ActivitiesFetcher) {
	activitiesFetcher = f
}

func (c *ActivitiesAPIController) Prepare() {
	c.EnableRender = false
}

func (c *ActivitiesAPIController) Get() {
	location := strings.TrimSpace(c.Ctx.Input.Param(":location"))
	if location == "" {
		c.writeJSON(http.StatusBadRequest, models.ErrorResponse{Error: "location is required"})
		return
	}

	ctx := c.Ctx.Request.Context()
	slug := location

	if !travelapi.IsCategorySlug(location) {
		slugCh := make(chan asyncResult[string], 1)
		go func() {
			slug, err := activitiesFetcher.LookupLocation(ctx, location)
			slugCh <- asyncResult[string]{data: slug, err: err}
		}()

		resolved, err := await(ctx, slugCh)
		if err != nil {
			c.fail(location, err)
			return
		}
		slug = resolved
	}

	catCh := make(chan asyncResult[models.CategoryResponse], 1)
	go func() {
		cat, err := activitiesFetcher.GetCategory(ctx, slug)
		catCh <- asyncResult[models.CategoryResponse]{data: cat, err: err}
	}()

	cat, err := await(ctx, catCh)
	if err != nil {
		c.fail(location, err)
		return
	}

	response := models.NewActivitiesResponse(location, cat)
	if len(response.Activities) == 0 {
		c.fail(location, fmt.Errorf("%w: %q", travelapi.ErrNoActivities, location))
		return
	}

	c.writeJSON(http.StatusOK, response)
}

func (c *ActivitiesAPIController) fail(location string, err error) {
	status, message := errorStatus(err)
	logs.Error("get-activities %q -> %d: %v", location, status, err)
	c.writeJSON(status, models.ErrorResponse{Error: message})
}

func errorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, travelapi.ErrLocationNotFound):
		return http.StatusNotFound, "location not found"
	case errors.Is(err, travelapi.ErrNoActivities):
		return http.StatusNotFound, "no activities found for this location"
	case errors.Is(err, travelapi.ErrTimeout):
		return http.StatusGatewayTimeout, "travel service timed out"
	case errors.Is(err, travelapi.ErrInvalidResponse):
		return http.StatusBadGateway, "travel service returned an invalid response"
	default:
		return http.StatusBadGateway, "travel service is unavailable"
	}
}
