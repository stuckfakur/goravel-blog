package responses

import (
	"time"

	"github.com/benaleo/goravelblog/app/models"
)

type BlogResponse struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Author    string    `json:"author"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func DtoBlogResponse(blog *models.Blog) BlogResponse {
	return BlogResponse{
		ID:        int64(blog.ID),
		Title:     blog.Title,
		Body:      blog.Body,
		Category:  blog.Category,
		Author:    blog.Author,
		Status:    blog.Status,
		CreatedAt: blog.CreatedAt,
		UpdatedAt: blog.UpdatedAt,
	}
}
