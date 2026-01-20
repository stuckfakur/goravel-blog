package seeders

import (
	"github.com/benaleo/goravelblog/app/models"
	"github.com/goravel/framework/facades"
)

type BlogSeeder struct {
}

// Signature The name and signature of the seeder.
func (s *BlogSeeder) Signature() string {
	return "BlogSeeder"
}

// Run executes the seeder logic.
func (s *BlogSeeder) Run() error {
	var blogs []models.Blog
	return facades.Orm().Factory().Count(10).Create(&blogs)
}
