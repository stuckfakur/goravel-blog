package requests

import (
	"github.com/benaleo/goravelblog/app/models"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/validation"
)

type BlogRequest struct {
	Title    string `form:"title" json:"title"`
	Body     string `form:"body" json:"body"`
	Category string `form:"category" json:"category"`
	Author   string `form:"author" json:"author"`
	Status   string `form:"status" json:"status"`
}

func (r *BlogRequest) Authorize(ctx http.Context) error {
	return nil
}

func (r *BlogRequest) Bind(ctx http.Context) error {
	return ctx.Request().Bind(r)
}

func (r *BlogRequest) Filters(ctx http.Context) map[string]string {
	return map[string]string{}
}

func (r *BlogRequest) Rules(ctx http.Context) map[string]string {
	return map[string]string{
		"title":    "required",
		"body":     "required",
		"category": "required",
		"author":   "required",
		"status":   "required|in:" + models.JoinAllBlogStatus(),
	}
}

func (r *BlogRequest) Messages(ctx http.Context) map[string]string {
	return map[string]string{
		//"title.required":    "Title wajib diisi",
		//"body.required":     "Body wajib diisi",
		//"category.required": "Body wajib diisi",
		//"author.required":   "Body wajib diisi",
		//"status.in":         "Status tidak valid",
	}
}

func (r *BlogRequest) Attributes(ctx http.Context) map[string]string {
	return map[string]string{
		"title":  "Judul",
		"body":   "Isi",
		"status": "Status Blog",
	}
}

func (r *BlogRequest) PrepareForValidation(ctx http.Context, data validation.Data) error {
	return nil
}
