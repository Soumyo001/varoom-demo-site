package controllers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"varoom/models"
	"varoom/services/travelapi"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

type ActivitiesFetcher interface {
	GetActivities(ctx context.Context, location string) (models.ActivitiesResponse, error)
}

type ActivitiesAPIController struct {
	beego.Controller
}

var activitiesFetcher ActivitiesFetcher

func SetActivitiesFetcher(f ActivitiesFetcher) {
	activitiesFetcher = f
}

func (c *ActivitiesAPIController) Prepare() {
	c.EnableRender = false
}

func (c *ActivitiesAPIController) GetActivities() {
	location := strings.TrimSpace(c.Ctx.Input.Param(":location"))
	if location == "" {
		c.writeJSON(http.StatusBadRequest, models.ErrorResponse{Error: "location is required"})
		return
	}

	result, err := activitiesFetcher.GetActivities(c.Ctx.Request.Context(), location)
	if err != nil {
		status, message := errorStatus(err)
		logs.Error("get-activities %q -> %d: %v", location, status, err)
		c.writeJSON(status, models.ErrorResponse{Error: message})
		return
	}

	c.writeJSON(http.StatusOK, result)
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

func (c *ActivitiesAPIController) writeJSON(status int, v any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = v
	if err := c.ServeJSON(); err != nil {
		logs.Error("get-activities: write JSON response: %v", err)
	}
}
