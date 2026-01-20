package factories

import (
	"math/rand"
	"time"

	"github.com/go-faker/faker/v4"
)

type BlogFactory struct {
}

// Definition Define the model's default state.
func (f *BlogFactory) Definition() map[string]any {
	status := []string{"DRAFT", "PUBLISHED", "ARCHIVED"}
	categories := []string{"TECHNOLOGY", "MATH", "AI"}
	timeDeletes := []any{nil, nil, time.Now().UnixNano()}
	return map[string]any{
		"status":     status[rand.Intn(len(status))],
		"title":      faker.Sentence(),
		"body":       faker.Paragraph(),
		"category":   categories[rand.Intn(len(categories))],
		"author":     faker.Name(),
		"deleted_at": timeDeletes[rand.Intn(len(timeDeletes))],
	}
}
