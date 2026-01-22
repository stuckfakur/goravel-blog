package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type HomeController struct {
	// Dependent services
}

func NewHomeController() *HomeController {
	return &HomeController{
		// Inject services
	}
}

func (r *HomeController) Index(ctx http.Context) http.Response {
	//return ctx.Response().View().Make("home.templ")
	return RenderTempl(ctx, home.Index())
}
