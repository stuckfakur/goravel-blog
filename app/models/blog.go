package models

import (
	"strings"
	"time"

	"github.com/benaleo/goravelblog/database/factories"
	"github.com/goravel/framework/contracts/database/factory"
	"github.com/goravel/framework/database/orm"
)

type Blog struct {
	orm.Model
	Title     string
	Body      string
	Category  string
	Author    string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	orm.SoftDeletes
}

func (b *Blog) Factory() factory.Factory {
	return &factories.BlogFactory{}
}

type BlogStatus string

type blogStatusEnum struct {
	DRAFT     BlogStatus
	PUBLISHED BlogStatus
	ARCHIVED  BlogStatus
}

var blogStatus = blogStatusEnum{
	DRAFT:     "DRAFT",
	PUBLISHED: "PUBLISHED",
	ARCHIVED:  "ARCHIVED",
}

func AllStatus() []string {
	return []string{
		string(blogStatus.DRAFT), string(blogStatus.PUBLISHED), string(blogStatus.ARCHIVED),
	}
}

func JoinBlogStatus(status string) string {
	return strings.Join(AllStatus(), status)
}

func JoinAllBlogStatus() string {
	allStatus := AllStatus()
	return strings.Join(allStatus, ",")
}
