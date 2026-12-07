package controllers

import (
	"errors"
	"fmt"
	"strings"
	"time"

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

	keyInternalAPIBaseURL = "INTERNALAPI::internal_api_base_url"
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

	internalAPIBaseURL := trimSlash(requiredString(keyInternalAPIBaseURL, &errs))
	c.InternalAPIBaseURL = fmt.Sprintf("%s:%d", internalAPIBaseURL, c.HTTPPort)

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if c.InternalAPITimeout <= c.TravelAPITimeout {
		return nil, fmt.Errorf("%s (%s) must be greater than %s (%s)",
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

func Get() *Config {
	if appConfig == nil {
		panic("config: Get() called before Load()")
	}
	return appConfig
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
