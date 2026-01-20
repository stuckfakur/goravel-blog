package models

import (
	"github.com/benaleo/goravelblog/database/factories"
	"github.com/goravel/framework/contracts/database/factory"
	"github.com/goravel/framework/database/orm"
)

type Blog struct {
	orm.Model
	Title    string
	Body     string
	Category string
	Author   string
	Status   string
	orm.SoftDeletes
}

func (b *Blog) Factory() factory.Factory {
	return &factories.BlogFactory{}
}
