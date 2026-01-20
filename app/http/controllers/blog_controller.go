package controllers

import (
	"fmt"

	"github.com/benaleo/goravelblog/app/http/requests"
	"github.com/benaleo/goravelblog/app/http/responses"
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

	if err := facades.Orm().Query().Find(&blogs); err != nil {
		fmt.Println("ORM ERROR:", err)

		return ctx.Response().
			Status(http.StatusInternalServerError).
			Json(http.Json{
				"code":    http.StatusInternalServerError,
				"message": "Something went wrong",
			})
	}

	return ctx.Response().
		Status(http.StatusOK).
		Json(http.Json{
			"code":    http.StatusOK,
			"message": "Success get all blogs",
			"data":    blogs,
		})
}

func (r *BlogController) Show(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")

	var blog models.Blog
	if err := facades.Orm().Query().Where("id", id).First(&blog); err != nil {
		return ctx.Response().Status(http.StatusNotFound).Json(http.Json{
			"code":    http.StatusNotFound,
			"message": "Blog not found",
		})
	}

	return ctx.Response().Status(http.StatusOK).Json(http.Json{
		"code":    http.StatusOK,
		"message": "Success get a blog",
		"data":    blog,
	})
}

func (r *BlogController) Store(ctx http.Context) http.Response {
	var req requests.BlogRequest

	if verrs, err := ctx.Request().ValidateRequest(&req); err != nil {
		return ctx.Response().Status(http.StatusUnprocessableEntity).Json(http.Json{
			"code":    http.StatusUnprocessableEntity,
			"message": "Validation failed",
			"error":   err.Error(),
		})
	} else if verrs != nil {
		return ctx.Response().Status(http.StatusUnprocessableEntity).Json(http.Json{
			"code":    http.StatusUnprocessableEntity,
			"message": "Validation failed",
			"errors":  verrs.All(),
		})
	}

	blog := models.Blog{
		Title:    req.Title,
		Body:     req.Body,
		Category: req.Category,
		Author:   req.Author,
		Status:   req.Status,
	}

	if err := facades.Orm().Query().Create(&blog); err != nil {
		return ctx.Response().Status(http.StatusInternalServerError).Json(http.Json{
			"code":    http.StatusInternalServerError,
			"message": "Something went wrong",
		})
	}

	return ctx.Response().Status(http.StatusCreated).Json(http.Json{
		"code":    http.StatusCreated,
		"message": "Success create a blog",
		"data":    responses.DtoBlogResponse(&blog),
	})
}

func (r *BlogController) Update(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var req requests.BlogRequest

	if verrs, err := ctx.Request().ValidateRequest(&req); err != nil {
		return ctx.Response().Status(http.StatusUnprocessableEntity).Json(http.Json{
			"code":    http.StatusUnprocessableEntity,
			"message": "Validation failed",
			"error":   err.Error(),
		})
	} else if verrs != nil {
		return ctx.Response().Status(http.StatusUnprocessableEntity).Json(http.Json{
			"code":    http.StatusUnprocessableEntity,
			"message": "Validation failed",
			"errors":  verrs.All(),
		})
	}

	var blog models.Blog
	if err := facades.Orm().Query().Where("id", id).First(&blog); err != nil {
		return ctx.Response().Status(http.StatusNotFound).Json(http.Json{
			"code":    http.StatusNotFound,
			"message": "Blog not found",
		})
	}

	blog.Title = req.Title
	blog.Body = req.Body
	blog.Category = req.Category
	blog.Author = req.Author
	blog.Status = req.Status

	if err := facades.Orm().Query().Save(&blog); err != nil {
		return ctx.Response().Status(http.StatusInternalServerError).Json(http.Json{
			"code":    http.StatusInternalServerError,
			"message": "Something went wrong",
		})
	}

	return ctx.Response().Status(http.StatusOK).Json(http.Json{
		"code":    http.StatusOK,
		"message": "Success update a blog",
		"data":    responses.DtoBlogResponse(&blog),
	})
}

func (r *BlogController) Destroy(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")

	res, err := facades.Orm().
		Query().
		Where("id", id).
		WhereNull("deleted_at").
		Delete(&models.Blog{})

	if err != nil {
		return ctx.Response().Status(http.StatusInternalServerError).Json(http.Json{
			"code":    http.StatusInternalServerError,
			"message": err.Error(),
		})
	}

	if res.RowsAffected == 0 {
		return ctx.Response().Status(http.StatusNotFound).Json(http.Json{
			"code":    http.StatusNotFound,
			"message": "Blog not found",
		})
	}

	return ctx.Response().Status(http.StatusOK).Json(http.Json{
		"code":    http.StatusOK,
		"message": "Success deleted a blog",
	})
}
