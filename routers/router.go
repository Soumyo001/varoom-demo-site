package routers

import (
	"varoom/controllers"
	"varoom/filters"
	"varoom/services/activities"
	"varoom/services/travelapi"

	beego "github.com/beego/beego/v2/server/web"
)

func Register(cfg *controllers.Config) {
	travel := travelapi.NewClient(cfg.TravelAPIBaseURL, cfg.TravelAPIOrigin, cfg.TravelAPITimeout)
	controllers.SetActivitiesFetcher(travel)

	internal := activities.NewClient(cfg.InternalAPIBaseURL, cfg.APIKey, cfg.InternalAPITimeout)
	controllers.SetActivitiesSource(internal)

	registerTemplateFuncs(cfg.ImageBaseURL, cfg.ImageTokenBaseURL)

	beego.ErrorController(&controllers.ErrorController{})

	// Filters
	beego.InsertFilter("/api/v1/*", beego.BeforeRouter, filters.RequireAPIKey(cfg.APIKey))

	// Pages: one controller per page
	beego.Router("/", &controllers.IndexController{}, "get:Get")
	beego.Router("/search", &controllers.SearchController{}, "get:Get")

	activitiesPage := &controllers.ActivitiesController{}
	beego.Router("/activities/:location", activitiesPage, "get:Get")
	beego.Router("/activities", activitiesPage, "get:Get")
	beego.Router("/activities/", activitiesPage, "get:Get")

	// API
	api := &controllers.ActivitiesAPIController{}
	beego.Router("/api/v1/get-activities/:location", api, "get:Get")
	beego.Router("/api/v1/get-activities", api, "get:Get")
	beego.Router("/api/v1/get-activities/", api, "get:Get")
}
