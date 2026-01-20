package controllers

import (
	"fmt"

	"github.com/benaleo/goravelblog/app/models"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type BlogController struct {
	// Dependent services
}

func NewBlogController() *BlogController {
	return &BlogController{
		// Inject services
	}
}

func (r *BlogController) Index(ctx http.Context) http.Response {
	fmt.Println("running get blogs")
	var blogs []models.Blog

	if err := facades.Orm().Query().Find(&blogs).Error; err != nil {
		return ctx.Response().Status(http.StatusInternalServerError).Json(http.Json{
			"code":    http.StatusInternalServerError,
			"message": "Something went wrong",
		})
	}

	return ctx.Response().Status(http.StatusOK).Json(http.Json{
		"code":    http.StatusOK,
		"message": "Success get all blogs",
		"blogs":   blogs,
	})
}

func (r *BlogController) Show(context http.Context) http.Response {
	//TODO implement me
	panic("implement me")
}

func (r *BlogController) Store(context http.Context) http.Response {
	//TODO implement me
	panic("implement me")
}

func (r *BlogController) Update(context http.Context) http.Response {
	//TODO implement me
	panic("implement me")
}

func (r *BlogController) Destroy(context http.Context) http.Response {
	//TODO implement me
	panic("implement me")
}
