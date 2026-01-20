package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type M20260120002848CreateBlogsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260120002848CreateBlogsTable) Signature() string {
	return "20260120002848_create_blogs_table"
}

// Up Run the migrations.
func (r *M20260120002848CreateBlogsTable) Up() error {
	if !facades.Schema().HasTable("blogs") {
		return facades.Schema().Create("blogs", func(table schema.Blueprint) {
			table.ID()
			table.TimestampsTz()
			table.String("title", 255)
			table.Text("body")
			table.String("category")
			table.String("author")
			table.String("status")
			table.SoftDeletesTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260120002848CreateBlogsTable) Down() error {
	return facades.Schema().DropIfExists("blogs")
}
