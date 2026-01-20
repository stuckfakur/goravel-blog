package routes

import (
	"github.com/goravel/framework/facades"

	"github.com/benaleo/goravelblog/app/http/controllers"
)

func Api() {
	userController := controllers.NewUserController()
	blogController := controllers.NewBlogController()

	api := facades.Route().Prefix("api/v1")

	facades.Route().Get("/users/{id}", userController.Show)
	api.Resource("/blog", blogController)
}
