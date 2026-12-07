package routers

import (
	"varoom/config"
	"varoom/controllers"
	"varoom/filters"
	"varoom/services/activities"
	"varoom/services/travelapi"

	beego "github.com/beego/beego/v2/server/web"
)

func Register(cfg *config.Config) {
	travel := travelapi.NewClient(cfg.TravelAPIBaseURL, cfg.TravelAPIOrigin, cfg.TravelAPITimeout)
	controllers.SetActivitiesFetcher(travel)

	internal := activities.NewClient(cfg.InternalAPIBaseURL, cfg.APIKey, cfg.InternalAPITimeout)
	controllers.SetActivitiesSource(internal)

	registerTemplateFuncs(cfg.ImageBaseURL, cfg.ImageTokenBaseURL)

	beego.ErrorController(&controllers.ErrorController{})

	// Filters
	beego.InsertFilter("/api/v1/*", beego.BeforeRouter, filters.RequireAPIKey(cfg.APIKey))

	// Pages
	pages := &controllers.PagesController{}
	beego.Router("/", pages, "get:Home")
	beego.Router("/search", pages, "get:Search")
	beego.Router("/activities/:location", pages, "get:Activities")
	beego.Router("/activities", pages, "get:Activities")
	beego.Router("/activities/", pages, "get:Activities")

	// API
	api := &controllers.ActivitiesAPIController{}
	beego.Router("/api/v1/get-activities/:location", api, "get:GetActivities")
	beego.Router("/api/v1/get-activities", api, "get:GetActivities")
	beego.Router("/api/v1/get-activities/", api, "get:GetActivities")
}
