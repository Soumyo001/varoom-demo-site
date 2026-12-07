package controllers

import (
	"net/http"
	"strings"
	"varoom/models"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

type ErrorController struct {
	beego.Controller
}

func (c *ErrorController) Error404() {
	c.respond(http.StatusNotFound, "not found",
		"Page not found",
		"The page you were looking for doesn't exist. Try searching for a destination instead.")
}

func (c *ErrorController) Error405() {
	c.respond(http.StatusMethodNotAllowed, "method not allowed",
		"Method not allowed",
		"This address can only be opened as a normal page.")
}

func (c *ErrorController) Error500() {
	c.respond(http.StatusInternalServerError, "internal server error",
		"Something went wrong on our side",
		"We couldn't load this page right now. Please try again in a moment.")
}

func (c *ErrorController) respond(status int, apiMessage, title, message string) {
	c.Ctx.Output.SetStatus(status)

	if strings.HasPrefix(c.Ctx.Request.URL.Path, "/api/") {
		c.EnableRender = false
		c.Data["json"] = models.ErrorResponse{Error: apiMessage}
		if err := c.ServeJSON(); err != nil {
			logs.Error("error page %d: writing JSON: %v", status, err)
		}
		return
	}

	c.Layout = "layout.tpl"
	c.TplName = "error.tpl"
	c.Data["Title"] = title
	c.Data["ErrorTitle"] = title
	c.Data["ErrorMessage"] = message
	c.Data["Location"] = ""
	if err := c.Render(); err != nil {
		logs.Error("error page %d: rendering: %v", status, err)
	}
	c.EnableRender = false
}
