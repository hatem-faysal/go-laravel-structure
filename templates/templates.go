// Package templates holds the files that laravel-structure installs in an application.
package templates

import (
	"embed"
	"io/fs"
)

// The make:* commands, and the generator they use.
var (
	//go:embed generator/generator.go
	Generator string
	//go:embed commands/Make.go.tmpl
	Make string
	//go:embed commands/MigrateRollback.go.tmpl
	MigrateRollback string
)

// Database is config/database.go, which reads DB_* from .env.
//
//go:embed config/database.go.tmpl
var Database string

//go:embed migrations
var migrations embed.FS

// StockMigration is a migration as laravel new writes it, and the same migration with the
// rollback function that Laravel PHP gives it as down().
type StockMigration struct {
	Name, Stock, WithRollback, Rollback string
}

// StockMigrations are the migrations that laravel new writes.
func StockMigrations() []StockMigration {
	stock := []StockMigration{
		{Name: "0001_01_01_000000_create_users_table", Rollback: "rollbackCreateUsersTable"},
		{Name: "0001_01_01_000001_create_sessions_table", Rollback: "rollbackCreateSessionsTable"},
		{Name: "0001_01_01_000002_create_cache_table", Rollback: "rollbackCreateCacheTable"},
		{Name: "0001_01_01_000003_create_jobs_table", Rollback: "rollbackCreateJobsTable"},
	}
	for i := range stock {
		stock[i].Stock = read("migrations/" + stock[i].Name + ".go.stock")
		stock[i].WithRollback = read("migrations/" + stock[i].Name + ".go.tmpl")
	}
	return stock
}

func read(name string) string {
	contents, err := fs.ReadFile(migrations, name)
	if err != nil {
		panic("templates: " + name + " is missing")
	}
	return string(contents)
}
