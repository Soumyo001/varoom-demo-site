package main

import (
	"os"
	"varoom/controllers"
	"varoom/routers"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

func main() {
	cfg, err := controllers.LoadConfig()
	if err != nil {
		logs.Critical("invalid conf/app.conf:\n%v", err)
		os.Exit(1)
	}

	routers.Register(cfg)

	logs.Info("starting %s on :%d (runmode=%s)", cfg.AppName, cfg.HTTPPort, cfg.RunMode)
	logs.Info("config OK -> TravelAPI timeout: %s | internal API: %s (timeout %s)",
		cfg.TravelAPITimeout, cfg.InternalAPIBaseURL, cfg.InternalAPITimeout)

	beego.Run()
}
