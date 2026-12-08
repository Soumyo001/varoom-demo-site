package controllers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

const (
	keyAppName         = "APP::appname"
	keyHTTPPort        = "APP::httpport"
	keyRunMode         = "APP::runmode"
	keyAutoRender      = "APP::autorender"
	keyCopyRequestBody = "APP::copyrequestbody"
	keyEnableDocs      = "APP::enabledocs"

	keyAPIKey = "API::X-Api-Key"

	keyTravelAPIBaseURL = "TRAVELAPI::travelapi_base_url"
	keyTravelAPIOrigin  = "TRAVELAPI::travelapi_origin"
	keyTravelAPITimeout = "TRAVELAPI::travelapi_timeout_seconds"

	keyInternalAPIHost    = "INTERNALAPI::internal_api_host"
	keyInternalAPITimeout = "INTERNALAPI::internal_api_timeout_seconds"

	keyImageBaseURL      = "IMAGES::image_base_url"
	keyImageTokenBaseURL = "IMAGES::image_token_base_url"
)

type Config struct {
	AppName            string
	HTTPPort           int
	RunMode            string
	APIKey             string
	TravelAPIBaseURL   string
	TravelAPIOrigin    string
	TravelAPITimeout   time.Duration
	InternalAPIBaseURL string
	InternalAPITimeout time.Duration
	ImageBaseURL       string
	ImageTokenBaseURL  string
}

var appConfig *Config

func LoadConfig() (*Config, error) {
	var errs []error

	c := &Config{
		AppName:            requiredString(keyAppName, &errs),
		HTTPPort:           requiredPort(keyHTTPPort, &errs),
		RunMode:            requiredRunMode(keyRunMode, &errs),
		APIKey:             requiredString(keyAPIKey, &errs),
		TravelAPIBaseURL:   trimSlash(requiredString(keyTravelAPIBaseURL, &errs)),
		TravelAPIOrigin:    requiredString(keyTravelAPIOrigin, &errs),
		TravelAPITimeout:   requiredSeconds(keyTravelAPITimeout, &errs),
		InternalAPITimeout: requiredSeconds(keyInternalAPITimeout, &errs),
		ImageBaseURL:       trimSlash(requiredString(keyImageBaseURL, &errs)),
		ImageTokenBaseURL:  trimSlash(requiredString(keyImageTokenBaseURL, &errs)),
	}

	internalAPIHost := trimSlash(requiredString(keyInternalAPIHost, &errs))
	c.InternalAPIBaseURL = fmt.Sprintf("%s:%d", internalAPIHost, c.HTTPPort)

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	// one activity call requires two travel API calls
	if c.InternalAPITimeout <= 2*c.TravelAPITimeout {
		return nil, fmt.Errorf("%s (%s) must be greater than twice %s (%s)",
			keyInternalAPITimeout, c.InternalAPITimeout,
			keyTravelAPITimeout, c.TravelAPITimeout)
	}

	beego.BConfig.AppName = c.AppName
	beego.BConfig.Listen.HTTPPort = c.HTTPPort
	beego.BConfig.RunMode = c.RunMode
	beego.BConfig.WebConfig.AutoRender = optionalBool(keyAutoRender, true)
	beego.BConfig.WebConfig.EnableDocs = optionalBool(keyEnableDocs, false)
	beego.BConfig.CopyRequestBody = optionalBool(keyCopyRequestBody, false)

	appConfig = c
	return c, nil
}

func requiredPort(key string, errs *[]error) int {
	value, err := beego.AppConfig.Int(key)
	if err != nil || value < 1 || value > 65535 {
		*errs = append(*errs, fmt.Errorf("key %q must be a port number between 1 and 65535", key))
		return 0
	}
	return value
}

func requiredRunMode(key string, errs *[]error) string {
	value := requiredString(key, errs)
	switch value {
	case "", beego.DEV, beego.PROD, "test":
		return value
	default:
		*errs = append(*errs, fmt.Errorf("key %q must be one of: %q, %q, %q", key, beego.DEV, beego.PROD, "test"))
		return ""
	}
}

func requiredString(key string, errs *[]error) string {
	value, err := beego.AppConfig.String(key)
	value = strings.TrimSpace(value)
	if err != nil || value == "" {
		*errs = append(*errs, fmt.Errorf("missing required key %q", key))
		return ""
	}
	return value
}

func requiredSeconds(key string, errs *[]error) time.Duration {
	value, err := beego.AppConfig.Int(key)
	if err != nil || value <= 0 {
		*errs = append(*errs, fmt.Errorf("key %q must be a positive number of seconds", key))
		return 0
	}
	return time.Duration(value) * time.Second
}

func optionalBool(key string, defaultValue bool) bool {
	value, err := beego.AppConfig.Bool(key)
	if err != nil {
		return defaultValue
	}
	return value
}

func trimSlash(s string) string {
	return strings.TrimRight(s, "/")
}

const (
	layoutTemplate    = "layouts/main.tpl"
	maxLocationLength = 100
)

type BaseController struct {
	beego.Controller
}

func (c *BaseController) Prepare() {
	c.Layout = layoutTemplate
}

func (c *BaseController) setTemplate(templateName string) {
	c.TplName = templateName
}

func (c *BaseController) render(status int, templateName string) {
	c.setTemplate(templateName)
	c.Ctx.Output.SetStatus(status)
	if err := c.Render(); err != nil {
		logs.Error("rendering %s: %v", templateName, err)
	}
	c.EnableRender = false
}

func (c *BaseController) renderError(status int, title, message, location string) {
	c.Data["Title"] = title
	c.Data["ErrorTitle"] = title
	c.Data["ErrorMessage"] = message
	c.Data["Location"] = location
	c.render(status, "pages/error.tpl")
}

func (c *BaseController) writeJSON(status int, v any) {
	c.EnableRender = false
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = v
	if err := c.ServeJSON(); err != nil {
		logs.Error("%s: writing JSON response: %v", c.Ctx.Request.URL.Path, err)
	}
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

type asyncResult[T any] struct {
	data T
	err  error
}

func await[T any](ctx context.Context, ch <-chan asyncResult[T]) (T, error) {
	select {
	case r := <-ch:
		return r.data, r.err
	case <-ctx.Done():
		var zero T
		return zero, fmt.Errorf("request cancelled by client: %w", ctx.Err())
	}
}
