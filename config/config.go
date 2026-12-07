package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

const (
	keyAPIKey             = "X-Api-Key"
	keyTravelAPIBaseURL   = "travelapi_base_url"
	keyTravelAPIOrigin    = "travelapi_origin"
	keyTravelAPITimeout   = "travelapi_timeout_seconds"
	keyInternalAPIBaseURL = "internal_api_base_url"
	keyInternalAPITimeout = "internal_api_timeout_seconds"
	keyImageBaseURL       = "image_base_url"
	keyImageTokenBaseURL  = "image_token_base_url"
)

type Config struct {
	AppName            string
	HTTPPort           int
	APIKey             string
	TravelAPIBaseURL   string
	TravelAPIOrigin    string
	TravelAPITimeout   time.Duration
	InternalAPIBaseURL string
	InternalAPITimeout time.Duration
	ImageBaseURL       string
	ImageTokenBaseURL  string
}

var current *Config

func Load() (*Config, error) {
	var errs []error

	c := &Config{
		AppName:            beego.BConfig.AppName,
		HTTPPort:           beego.BConfig.Listen.HTTPPort,
		APIKey:             requiredString(keyAPIKey, &errs),
		TravelAPIBaseURL:   strings.TrimRight(requiredString(keyTravelAPIBaseURL, &errs), "/"),
		TravelAPIOrigin:    requiredString(keyTravelAPIOrigin, &errs),
		TravelAPITimeout:   requiredSeconds(keyTravelAPITimeout, &errs),
		InternalAPIBaseURL: strings.TrimRight(requiredString(keyInternalAPIBaseURL, &errs), "/"),
		InternalAPITimeout: requiredSeconds(keyInternalAPITimeout, &errs),
		ImageBaseURL:       strings.TrimRight(requiredString(keyImageBaseURL, &errs), "/"),
		ImageTokenBaseURL:  strings.TrimRight(requiredString(keyImageTokenBaseURL, &errs), "/"),
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if c.InternalAPITimeout <= c.TravelAPITimeout {
		return nil, fmt.Errorf("%s (%s) must be greater than %s (%s)",
			keyInternalAPITimeout, c.InternalAPITimeout,
			keyTravelAPITimeout, c.TravelAPITimeout)
	}

	current = c
	return c, nil
}

func Get() *Config {
	if current == nil {
		panic("config: Get() called before Load()")
	}
	return current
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
