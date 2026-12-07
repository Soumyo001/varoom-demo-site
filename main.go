package main

import (
	"os"
	"varoom/config"
	"varoom/routers"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logs.Critical("invalid conf/app.conf:\n%v", err)
		os.Exit(1)
	}

	routers.Register(cfg)

	logs.Info("starting %s on :%d", cfg.AppName, cfg.HTTPPort)
	logs.Info("config OK -> TravelAPI timeout: %s | internal API timeout: %s | origin: %s",
		cfg.TravelAPITimeout, cfg.InternalAPITimeout, cfg.TravelAPIOrigin)

	beego.Run()
}
