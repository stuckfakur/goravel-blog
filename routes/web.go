package routes

import (
	"github.com/benaleo/goravelblog/app/http/controllers"
	"github.com/goravel/framework/facades"
)

func Web() {
	homeController := controllers.NewHomeController()
	facades.Route().Get("/", homeController.Index)
}
