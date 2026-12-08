package controllers

import "net/http"

type IndexController struct {
	BaseController
}

func (c *IndexController) Get() {
	c.Data["Title"] = "Find Activities and Things To Do"
	c.render(http.StatusOK, "pages/index.tpl")
}
