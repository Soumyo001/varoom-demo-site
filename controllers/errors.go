package controllers

import (
	"net/http"
	"strings"
	"varoom/models"
)

type ErrorController struct {
	BaseController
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
	if strings.HasPrefix(c.Ctx.Request.URL.Path, "/api/") {
		c.writeJSON(status, models.ErrorResponse{Error: apiMessage})
		return
	}

	c.renderError(status, title, message, "")
}
