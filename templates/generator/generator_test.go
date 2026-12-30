package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// app writes a minimal application: go.mod and the given files.
func app(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["go.mod"] = "module app\n\ngo 1.27\n"
	for name, contents := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestNames(t *testing.T) {
	cases := []struct{ in, pascal, snake, plural string }{
		{"post", "Post", "post", "posts"},
		{"blog_post", "BlogPost", "blog_post", "blog_posts"},
		{"Category", "Category", "category", "categories"},
		{"Box", "Box", "box", "boxes"},
		{"Day", "Day", "day", "days"},
		{"HTTPClient", "HTTPClient", "http_client", "http_clients"},
	}
	for _, c := range cases {
		if got := PascalCase(c.in); got != c.pascal {
			t.Errorf("PascalCase(%q) = %q, want %q", c.in, got, c.pascal)
		}
		if got := SnakeCase(c.pascal); got != c.snake {
			t.Errorf("SnakeCase(%q) = %q, want %q", c.pascal, got, c.snake)
		}
		if got := Plural(c.snake); got != c.plural {
			t.Errorf("Plural(%q) = %q, want %q", c.snake, got, c.plural)
		}
	}
}

func TestModel(t *testing.T) {
	root := app(t, map[string]string{"app/Models/User.go": "package models\n\ntype User struct{}\n"})

	made, err := Model(root, "post")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(made.Created, ","); got != "app/Models/Post.go" {
		t.Fatalf("created %s", got)
	}
	post := read(t, root, "app/Models/Post.go")
	for _, want := range []string{"package models\n", "// Post is a row of the posts table.", "type Post struct {", "ID        int64     `json:\"id\"`"} {
		if !strings.Contains(post, want) {
			t.Errorf("Post.go lacks %q:\n%s", want, post)
		}
	}

	if _, err := Model(root, "Admin/Post"); err == nil || !strings.Contains(err.Error(), "directly in app/Models") {
		t.Errorf("a model in a subfolder: %v", err)
	}
	if _, err := Model(root, "bad-name!"); err == nil {
		t.Error("a bad name was accepted")
	}
}

func TestExistingFileChangesNothingAndShowsTheDiff(t *testing.T) {
	mine := "package models\n\n// my code\ntype Post struct{}\n"
	root := app(t, map[string]string{"app/Models/Post.go": mine})

	_, err := Model(root, "Post")
	if err == nil {
		t.Fatal("an existing model was overwritten")
	}
	for _, want := range []string{"app/Models/Post.go already exists; nothing was changed.", "-// my code", "+type Post struct {"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error lacks %q:\n%s", want, err)
		}
	}
	if got := read(t, root, "app/Models/Post.go"); got != mine {
		t.Errorf("the file changed:\n%s", got)
	}
}

func TestControllers(t *testing.T) {
	root := app(t, map[string]string{
		"app/Models/User.go":                      "package models\n",
		"app/Http/Controllers/welcome/welcome.go": "package welcome\n",
	})

	if _, err := Controller(root, "PostController", ""); err != nil {
		t.Fatal(err)
	}
	plain := read(t, root, "app/Http/Controllers/PostController.go")
	for _, want := range []string{"package controllers\n", "type PostController struct{}", "func (PostController) Index(r *web.Request) *web.Response {", "route.Get(\"/\", controllers.PostController{}.Index)"} {
		if !strings.Contains(plain, want) {
			t.Errorf("PostController.go lacks %q:\n%s", want, plain)
		}
	}

	if _, err := Controller(root, "Api/CategoryController", "category"); err != nil {
		t.Fatal(err)
	}
	api := read(t, root, "app/Http/Controllers/Api/CategoryController.go")
	for _, want := range []string{
		"package api\n",
		"\"app/app/Models\"",
		"categories, err := model.Query[models.Category]().Latest(\"created_at\").Get(r)",
		"category, err := model.FromRoute[models.Category](r, \"category\")",
		"route.Get(\"/categories/{category}\", api.CategoryController{}.Show)",
	} {
		if !strings.Contains(api, want) {
			t.Errorf("CategoryController.go lacks %q:\n%s", want, api)
		}
	}
}

func TestRequestsAndMiddleware(t *testing.T) {
	root := app(t, map[string]string{})

	if _, err := Request(root, "StorePostRequest"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, root, "app/Http/Requests/StorePostRequest.go"); !strings.Contains(got, "package requests\n") || !strings.Contains(got, "func (f *StorePostRequest) Rules() validation.Rules {") {
		t.Errorf("StorePostRequest.go:\n%s", got)
	}

	if _, err := Middleware(root, "EnsureTokenIsValid"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, root, "app/Http/Middleware/EnsureTokenIsValid.go"); !strings.Contains(got, "package middleware\n") || !strings.Contains(got, "return next(r)") {
		t.Errorf("EnsureTokenIsValid.go:\n%s", got)
	}
}

const migrationsList = `package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_01_02_030405_create_posts_table", Run: createPostsTable},
	{Name: "2026_01_02_030406_add_slug_to_posts_table", Run: addSlugToPostsTable},
	{Name: "2026_01_02_030407_backfill_slugs", Run: backfillSlugs},
}
`

const createPosts = `package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
	})
}
`

func TestRollback(t *testing.T) {
	root := app(t, map[string]string{
		"database/migrations/migrations.go":                                migrationsList,
		"database/migrations/2026_01_02_030405_create_posts_table.go":      createPosts,
		"database/migrations/2026_01_02_030406_add_slug_to_posts_table.go": "package migrations\n\nimport \"context\"\n\nfunc addSlugToPostsTable(ctx context.Context) error {\n\treturn nil\n}\n",
		"database/migrations/2026_01_02_030407_backfill_slugs.go":          "package migrations\n\nimport \"context\"\n\nfunc backfillSlugs(ctx context.Context) error {\n\treturn nil\n}\n",
	})

	made, err := Rollback(root, "create_posts_table")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(made.Updated, ","); got != "database/migrations/2026_01_02_030405_create_posts_table.go,database/migrations/migrations.go" {
		t.Errorf("updated %s", got)
	}
	created := read(t, root, "database/migrations/2026_01_02_030405_create_posts_table.go")
	if !strings.HasSuffix(created, "// rollbackCreatePostsTable undoes createPostsTable, as down() does in Laravel PHP.\nfunc rollbackCreatePostsTable(ctx context.Context) error {\n\treturn schema.DropIfExists(ctx, \"posts\")\n}\n") {
		t.Errorf("the migration:\n%s", created)
	}
	list := read(t, root, "database/migrations/migrations.go")
	for _, want := range []string{"import (\n\t\"context\"\n\n\t\"go.laravel.com/db\"\n)", "var Rollbacks = map[string]func(context.Context) error{\n\t\"2026_01_02_030405_create_posts_table\": rollbackCreatePostsTable,\n}"} {
		if !strings.Contains(list, want) {
			t.Errorf("migrations.go lacks %q:\n%s", want, list)
		}
	}

	if _, err := Rollback(root, "add_slug_to_posts_table"); err != nil {
		t.Fatal(err)
	}
	altered := read(t, root, "database/migrations/2026_01_02_030406_add_slug_to_posts_table.go")
	if !strings.Contains(altered, "import (\n\t\"context\"\n\n\t\"go.laravel.com/schema\"\n)") || !strings.Contains(altered, "return schema.Alter(ctx, \"posts\", func(table *schema.Blueprint) {\n\t})") {
		t.Errorf("the migration:\n%s", altered)
	}

	if _, err := Rollback(root, "2026_01_02_030407_backfill_slugs"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, root, "database/migrations/2026_01_02_030407_backfill_slugs.go"); !strings.Contains(got, "func rollbackBackfillSlugs(ctx context.Context) error {\n\treturn nil\n}") {
		t.Errorf("the migration:\n%s", got)
	}
	list = read(t, root, "database/migrations/migrations.go")
	if len(regexp.MustCompile(`(?m)^\t"\w+": +rollback\w+,$`).FindAllString(list, -1)) != 3 {
		t.Errorf("Rollbacks:\n%s", list)
	}

	before := read(t, root, "database/migrations/2026_01_02_030405_create_posts_table.go")
	if _, err := Rollback(root, "create_posts_table"); err == nil || !strings.Contains(err.Error(), "already has a rollback function") {
		t.Errorf("a second rollback: %v", err)
	}
	if read(t, root, "database/migrations/2026_01_02_030405_create_posts_table.go") != before {
		t.Error("a refused rollback changed the migration")
	}
	if _, err := Rollback(root, "missing"); err == nil || !strings.Contains(err.Error(), "there's no migration called `missing`") {
		t.Errorf("a missing migration: %v", err)
	}
}

func TestUnifiedDiff(t *testing.T) {
	if UnifiedDiff("a.go", "same\n", "same\n") != "" {
		t.Error("equal files differ")
	}
	old := "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\n"
	new := "a\nB\nc\nd\ne\nf\ng\nh\ni\nj\nK\n"
	want := `--- a.go
+++ a.go (new)
@@ -1,5 +1,5 @@
 a
-b
+B
 c
 d
 e
@@ -8,4 +8,4 @@
 h
 i
 j
-k
+K
`
	if got := UnifiedDiff("a.go", old, new); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
