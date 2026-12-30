# go-laravel-structure

[![CI](https://github.com/hatem-faysal/go-laravel-structure/actions/workflows/ci.yml/badge.svg)](https://github.com/hatem-faysal/go-laravel-structure/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/hatem-faysal/go-laravel-structure.svg)](https://pkg.go.dev/github.com/hatem-faysal/go-laravel-structure)

Give your [Laravel for Go](https://laravel.com/go) application the folder structure every Laravel developer already knows.

```text
handlers/   →  app/Http/Controllers/
models/     →  app/Models/
commands/   →  app/Console/Commands/
events/     →  app/Events/
listeners/  →  app/Listeners/
jobs/       →  app/Jobs/
services/   →  app/Services/
```

Only the files move, and the imports that point to them. Your code, the framework and its upgrades stay exactly as they are. It also sets the database in `.env` the Laravel way, and adds `make:model`, `make:controller`, `make:request`, `make:middleware` and `migrate:rollback`.

It's the Go version of [cargo-laravel-structure](https://github.com/hatem-faysal/cargo-laravel-structure), which does the same for Laravel for Rust.

## Installation

```shell
go install github.com/hatem-faysal/go-laravel-structure/cmd/laravel-structure@latest
```

Requires Go 1.24 or newer. The command is installed in `$(go env GOPATH)/bin`, which must be on your `PATH`.

## Getting started

### The first time

1. Create the application:

   ```shell
   laravel new example-app --go
   cd example-app
   ```

2. Move it into the Laravel structure:

   ```shell
   laravel-structure
   ```

   To see what would change first, without changing anything, run `laravel-structure --dry-run`.

3. Set the database in `.env`. A new application comes with:

   ```dotenv
   DATABASE_URL=postgres://postgres@127.0.0.1/laravel
   ```

   Replace that line with your database, as in Laravel PHP. For MySQL:

   ```dotenv
   DB_CONNECTION=mysql
   DB_HOST=127.0.0.1
   DB_PORT=3306
   DB_DATABASE=example_app
   DB_USERNAME=root
   DB_PASSWORD=secret
   ```

   Then run the tool again, so it turns on the MySQL driver:

   ```shell
   laravel-structure
   ```

   Create the database (`example_app` here) in MySQL first if it doesn't exist.

4. Create the tables:

   ```shell
   go run . migrate
   ```

5. Start the application, then open http://127.0.0.1:8000:

   ```shell
   npm run dev
   ```

### Every time after that

Start the application:

```shell
npm run dev
```

`npm run dev` runs the server, the queue and Vite together, and restarts the server when you save a file. Stop it with `Ctrl+C`.

### After a change

| You changed | Run |
|---|---|
| Go code in `app/`, `routes/`, `config/` | nothing: `npm run dev` restarts by itself |
| Added a migration | `go run . migrate` |
| Want to undo the last `migrate` | `go run . migrate:rollback` |
| Edited a migration that already ran | `go run . migrate:rollback`, then `go run . migrate` |
| `DB_CONNECTION` in `.env` | `laravel-structure`, then restart `npm run dev` |
| Anything else in `.env` | nothing: `npm run dev` restarts by itself |
| `package.json` | `npm install`, then restart `npm run dev` |

## Why `go run .` and not `laravel`

Laravel PHP's application folder is `app/`. The `laravel` command builds a Laravel for Go application into a file named `app` and runs it, so once `app/` is a folder, `laravel dev`, `laravel migrate` and the other application commands stop working: they fail with `Permission denied`.

Your application is itself the command, as `php artisan` is in Laravel PHP. So run its commands with `go run .`, and start it with `npm run dev`, which is what `laravel dev` runs:

```shell
go run . migrate              # php artisan migrate
go run . make:model Post      # php artisan make:model Post
npm run dev                   # composer run dev
```

Keep using `laravel new` to create applications. Inside Docker, the [Dockerfile](#docker) below adds a `laravel` command that does all this for you, so there `laravel migrate` works as usual.

For a shorter command, add an alias to your shell:

```shell
alias artisan='go run .'
artisan migrate
```

## Database

Set the database in `.env` as in Laravel PHP:

```dotenv
DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=example_app
DB_USERNAME=root
DB_PASSWORD=secret
```

| Database | `DB_CONNECTION` | Default `DB_PORT` |
|---|---|---|
| MySQL | `mysql` | `3306` |
| MariaDB | `mariadb` | `3306` |
| Postgres | `pgsql` | `5432` |
| SQLite | `sqlite` (`DB_DATABASE` is the file, `database/database.sqlite` by default) | |

After you change `DB_CONNECTION`, run the tool, so it turns on the matching driver in `bootstrap/app.go` and runs `go mod tidy`:

```shell
laravel-structure
```

The tool installs `config/database.go`, which reads these values, as `config/database.php` does in Laravel PHP, and connects it in `bootstrap/app.go`. It also removes the `DATABASE_URL` line from `.env`, since it would win over `DB_*`. You can still set `DATABASE_URL` instead of the `DB_*` values if you prefer one line.

If the database runs in Docker, `DB_HOST` must be an address your machine can reach, such as `127.0.0.1` with a published port. The container's name only works from inside Docker.

## Commands

Use `go run .` where you used `php artisan`:

| Laravel PHP | Laravel for Go |
|---|---|
| `php artisan serve` | `go run . serve` |
| `composer run dev` | `npm run dev` (server, queue and Vite together) |
| `php artisan migrate` | `go run . migrate` |
| `php artisan migrate:rollback` | `go run . migrate:rollback` ¹ |
| `php artisan migrate:rollback --step=2` | `go run . migrate:rollback --step=2` ¹ |
| `php artisan migrate:fresh` | `go run . migrate:fresh` |
| `php artisan migrate:fresh --seed` | `go run . migrate:fresh --seed` |
| `php artisan db:seed` | `go run . db:seed` |
| `php artisan migrate:status` | `go run . migrate:status` |
| `php artisan make:migration create_posts_table` | `go run . make:migration create_posts_table`, then `go run . make:rollback create_posts_table` ¹ |
| `php artisan make:model Post` | `go run . make:model Post` ¹ |
| `php artisan make:controller PostController` | `go run . make:controller PostController` ¹ |
| `php artisan make:request StorePostRequest` | `go run . make:request StorePostRequest` ¹ |
| `php artisan make:middleware EnsureTokenIsValid` | `go run . make:middleware EnsureTokenIsValid` ¹ |
| `php artisan route:list` | `go run . route:list` |
| `php artisan queue:work` | `go run . queue:work` |
| `php artisan test` | `go test ./...` |
| `composer require vendor/package` | `go get module/path` |

¹ Added by this package. `laravel-structure` installs them in your application, in `app/Console/Commands/`, where Laravel keeps an application's own commands, and registers them in `commands.All`. Each one creates the file in its Laravel folder, so it compiles right away:

| Command | Creates | Use it as |
|---|---|---|
| `make:model Post` | `app/Models/Post.go` | `models.Post` |
| `make:controller PostController` | `app/Http/Controllers/PostController.go` | `controllers.PostController{}.Index` |
| `make:controller PostController --model=Post` | the same, with `Index` and `Show` for `Post` | `controllers.PostController{}.Show` |
| `make:controller Api/UserController` | `app/Http/Controllers/Api/UserController.go` | `api.UserController{}.Index` |
| `make:request StorePostRequest` | `app/Http/Requests/StorePostRequest.go` | `r.Validate[requests.StorePostRequest]()` |
| `make:middleware EnsureTokenIsValid` | `app/Http/Middleware/EnsureTokenIsValid.go` | `.Middleware(middleware.EnsureTokenIsValid{})` |
| `make:rollback create_posts_table` | the rollback function in the migration's file | `go run . migrate:rollback` |

A controller is a type with one method per action, so it reads like a Laravel controller class. The import paths follow the folders: `"app/app/Models"`, `"app/app/Http/Controllers"`, `"app/app/Http/Requests"`. The first `app` is the module's name from `go.mod`, the second the folder.

### Rollback

`go run . migrate:rollback` works as in Laravel PHP. Laravel for Go's migrations only run forward, so this package adds the other direction: each migration can have a rollback function, Laravel PHP's `down`, listed in `migrations.Rollbacks` next to `migrations.All`.

| Laravel PHP | Laravel for Go |
|---|---|
| `public function up(): void` | `func createPostsTable(ctx context.Context) error` |
| `public function down(): void` | `func rollbackCreatePostsTable(ctx context.Context) error` |
| `Schema::dropIfExists('posts')` | `schema.DropIfExists(ctx, "posts")` |

`php artisan make:migration` writes `up` and `down` in one step. Laravel for Go doesn't let an application replace its own `make:migration`, so here it is two commands:

```shell
go run . make:migration add_phone_to_users_table
go run . make:rollback add_phone_to_users_table
```

`make:rollback` adds the rollback function to the migration's file and registers it. For a `create_*_table` migration, it already drops the table. For `add_*_to_*_table`, it writes an empty `schema.Alter` for you to fill in:

```go
func addPhoneToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("phone").Nullable()
	})
}

// rollbackAddPhoneToUsersTable undoes addPhoneToUsersTable, as down() does in Laravel PHP.
func rollbackAddPhoneToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("phone")
	})
}
```

```shell
go run . migrate                      # adds phone, in a new batch
go run . migrate:rollback             # removes it: rolls back the last batch
go run . migrate:rollback --step=2    # rolls back the last 2 migrations
go run . migrate:rollback --batch=3   # rolls back batch 3
go run . migrate                      # runs the rolled-back migrations again
```

| Option | Does |
|---|---|
| `--step=N` | Rolls back the last N migrations |
| `--batch=N` | Rolls back the migrations of batch N |
| `--database=NAME` | Uses that connection |
| `--force` | Runs in production without asking |

Each migration is rolled back in a transaction, together with its row in the `migrations` table, so a rollback that fails leaves both as they were.

One difference from Laravel PHP: if a migration to roll back has no rollback function, Laravel PHP forgets that it ran and leaves its tables, so the next `migrate` fails. This package rolls back nothing instead, and lists the migrations that need one, with the `make:rollback` command for each.

The migrations `laravel new` writes (`users`, `sessions`, `cache`, `jobs`) get their rollback when you run `laravel-structure`, as long as you haven't changed them.

Run `go run . list` to see every command.

## The new structure

| Before | After |
|---|---|
| `handlers/` | `app/Http/Controllers/` |
| `models/` | `app/Models/` |
| `commands/` | `app/Console/Commands/` |
| `events/`, `listeners/` | `app/Events/`, `app/Listeners/` |
| `jobs/` | `app/Jobs/` |
| `services/` | `app/Services/` |
| `policies/`, `mail/`, `notifications/` | `app/Policies/`, `app/Mail/`, `app/Notifications/` |
| `bootstrap/`, `database/`, `resources/`, `routes/`, `storage/`, `tests/`, `main.go` | unchanged |

Files follow Laravel's naming: a file named after the type it declares takes the type's name, so `models/user.go`, which declares `User`, becomes `app/Models/User.go`. Package names stay the same, so your code still reads `models.User`.

## What the tool changes

- **Moves the files** of each folder above to its new place. Files you added yourself move too, by the same rules.
- **Updates every import** of a moved package, such as `"app/models"` to `"app/app/Models"`, in all your Go files, tests included.
- **Removes the `app` binary** that `laravel dev` built, and its line in `.gitignore`, so `app/` is a folder git sees.
- **Updates paths in Markdown files** such as `AGENTS.md`, so the docs and AI agents describe the new structure.
- **Adds the `make:*` commands and `migrate:rollback`** in `app/Console/Commands/`, and registers them in `commands.All`. Running the tool again updates them, unless you edited them. It also adds `migrations.Rollbacks` and the rollbacks of the migrations `laravel new` wrote. See [Rollback](#rollback).
- **Sets up the database**: `config/database.go` reads `DB_HOST`, `DB_DATABASE` and the other `DB_*` values from `.env`, and `bootstrap/app.go` uses the driver that matches `DB_CONNECTION`. See [Database](#database).

## Safety

- **See before you change.** `--dry-run` lists every change and prints its diff, without making it.
- **Safe to run twice.** A second run finds nothing to do. `go run . make:controller PostController` on a controller that already exists changes nothing: it stops and prints the difference from a new one.
- **Your code is never overwritten.** If a file would move onto one that already exists, say `app/Models/User.go` with your own code, the whole run stops before anything changes, and names the file in the way.
- **Your edits are kept.** The files the tool installs (`config/database.go`, `app/Console/Commands/`) end with a checksum. If you edited one, the next run keeps it and prints what the update would change. To take the update, delete the file and run the tool again.
- **It checks the result.** After the changes, the tool runs `go build ./...` and compiles the tests. If that fails, it puts every file back exactly as it was. A run is either complete, or nothing changed.
- **It only runs on a Laravel for Go project**, one whose `go.mod` requires `go.laravel.com`.

## Options

| Option | Description |
|---|---|
| `--dry-run` | Show what would change without changing anything. |
| `--path <DIR>` | Run on another folder instead of the current one. |
| `--no-check` | Skip `go build` after the changes. |
| `--version` | Print the version. |

## Upgrading Laravel

The tool only moves your files and updates your imports. It doesn't patch or wrap the framework, so `go get -u go.laravel.com` and new Laravel releases work as usual.

## Questions people asked

**Is it safe to run on a project that already has controllers?** Yes. The first run moves them and updates only the imports that point to them. The second run does nothing. See [Safety](#safety).

**What if a file already exists with my code?** It never merges. A file in the way of a move stops the whole run before anything changes. An installed file you edited is kept, and the run prints the diff it didn't apply. `make:*` on an existing file changes nothing and prints the diff.

**Can I undo a migration, like `down()` and `migrate:rollback`?** Yes. See [Rollback](#rollback).

**Did the Laravel layout conflict with Laravel for Go's own?** Once: the `laravel` command builds the application into a file named `app`, which can't sit next to an `app/` folder. That's why the application's commands run with `go run .`, and why the tool removes the old `app` binary. See [Why `go run .` and not `laravel`](#why-go-run--and-not-laravel). Laravel for Go also doesn't let an application replace `make:migration`, so rollbacks have their own `make:rollback`.

**How does `make:model` map to Go?** `make:model Post` creates `app/Models/Post.go` with a `Post` struct (`ID`, `CreatedAt`, `UpdatedAt`). Add one field per column, and use it as `models.Post` right away. The table, `posts`, is the plural of its name, and comes from `make:migration`, as in Laravel.

## Contributing

The folder rules live in [`internal/structure/layout.go`](internal/structure/layout.go). To move another folder, add one line there:

```go
{"handlers", "app/Http/Controllers"},
```

The files the tool installs are in [`templates/`](templates). Run the tests with `go test ./...`. They convert the stock application in `internal/structure/testdata/app`.

## Example: a full CRUD

A complete create, read, update and delete API in Laravel for Go, built the Laravel way, one command per file. Every file below was run and tested.

It assumes an application created with `laravel new example-app --go` and structured with `laravel-structure`.

| Step | Command | File |
|---|---|---|
| 1 | `go run . make:migration create_posts_table` and `go run . make:rollback create_posts_table` | `database/migrations/<date>_create_posts_table.go` |
| 2 | `go run . make:model Post` | `app/Models/Post.go` |
| 3 | `go run . make:request StorePostRequest` | `app/Http/Requests/StorePostRequest.go` |
| 4 | `go run . make:request UpdatePostRequest` | `app/Http/Requests/UpdatePostRequest.go` |
| 5 | `go run . make:controller PostController --model=Post` | `app/Http/Controllers/PostController.go` |
| 6 | edit by hand | `routes/api.go` |

### 1. Migration

```shell
go run . make:migration create_posts_table
go run . make:rollback create_posts_table
```

`database/migrations/<date>_create_posts_table.go`, once you add the columns:

```go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("body")
		table.Boolean("published").Default(false)
		table.Timestamps()
	})
}

// rollbackCreatePostsTable undoes createPostsTable, as down() does in Laravel PHP.
func rollbackCreatePostsTable(ctx context.Context) error {
	return schema.DropIfExists(ctx, "posts")
}
```

Run it:

```shell
go run . migrate
```

Changed a migration that already ran on your machine? Undo it with `go run . migrate:rollback`, then run `go run . migrate` again. Or rebuild the whole database with `go run . migrate:fresh`, which drops every table.

### 2. Model

```shell
go run . make:model Post
```

`app/Models/Post.go`: one field per column.

```go
package models

import "time"

// Post is a row of the posts table.
type Post struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

The model's table is the plural of its name: `Post` reads `posts`.

### 3. Form request for creating

```shell
go run . make:request StorePostRequest
```

`app/Http/Requests/StorePostRequest.go`: the fields the client sends, and their rules. A request that breaks a rule gets a `422` with the errors.

```go
package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// StorePostRequest is the input for creating a post.
type StorePostRequest struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
}

// Rules returns the validation rules, as rules() does in Laravel PHP.
func (f *StorePostRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}
```

### 4. Form request for updating

```shell
go run . make:request UpdatePostRequest
```

`app/Http/Requests/UpdatePostRequest.go`: the same fields and rules, named `UpdatePostRequest`.

### 5. Controller

```shell
go run . make:controller PostController --model=Post
```

`app/Http/Controllers/PostController.go`: one method per action, named like Laravel's resource actions.

```go
package controllers

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/app/Http/Requests"
	"app/app/Models"
)

// PostController handles the posts routes, as a controller does in Laravel PHP.
type PostController struct{}

// Index lists the posts: GET /api/posts
func (PostController) Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

// Store creates a post: POST /api/posts
func (PostController) Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.StorePostRequest]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: input.Title, Body: input.Body, Published: input.Published}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Created(post)
}

// Show shows one post: GET /api/posts/{post}
func (PostController) Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

// Update changes a post: PUT /api/posts/{post}
func (PostController) Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[requests.UpdatePostRequest]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &post, db.Values{"title": input.Title, "body": input.Body, "published": input.Published})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

// Destroy deletes a post: DELETE /api/posts/{post}
func (PostController) Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Post deleted."})
}
```

How it reads, coming from Laravel PHP:

| Laravel PHP | Laravel for Go |
|---|---|
| `Post::latest()->get()` | `model.Query[models.Post]().Latest("created_at").Get(r)` |
| `Post::create([...])` | `model.Create(r, &post)` |
| `$post->update([...])` | `model.Update(r, &post, db.Values{...})` |
| `$post->delete()` | `model.Delete(r, &post)` |
| `show(Post $post)` (route model binding) | `model.FromRoute[models.Post](r, "post")`; a missing id returns `404` |
| `store(StorePostRequest $request)` | `r.Validate[requests.StorePostRequest]()` |
| `return response()->json($post, 201)` | `web.Created(post)` |
| `return view('posts.index', ['posts' => $posts])` | `web.View("posts.index", map[string]any{"Posts": posts})` |

### 6. Routes

`routes/api.go`. Every route here starts with `/api`.

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/app/Http/Controllers"
)

func API(route *routing.Router, cfg *config.Config) {
	posts := controllers.PostController{}
	route.Get("/posts", posts.Index)
	route.Post("/posts", posts.Store)
	route.Get("/posts/{post}", posts.Show)
	route.Put("/posts/{post}", posts.Update)
	route.Delete("/posts/{post}", posts.Destroy)
}
```

Check the routes with `go run . route:list`.

### A page with a view

Views are Laravel's Blade files, written with Go's `html/template`, in `resources/views`. Name them with dots, as in Laravel PHP: `posts.index` is `resources/views/posts/index.html`. Every value is escaped, as `{{ }}` does in Blade.

`resources/views/posts/index.html`:

```html
<!doctype html>
<html>
<body>
    <h1>Posts</h1>
    <ul>
    {{range .Posts}}
        <li><a href="/posts/{{.ID}}">{{.Title}}</a></li>
    {{else}}
        <li>No posts yet.</li>
    {{end}}
    </ul>
</body>
</html>
```

A method in `PostController`:

```go
// Page shows the posts page: GET /posts
func (PostController) Page(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("posts.index", map[string]any{"Posts": posts})
}
```

And its route, in `routes/web.go`:

```go
route.Get("/posts", controllers.PostController{}.Page)
```

While `npm run dev` runs, a view you save shows on the next request, without a restart.

### 7. Try it

```shell
go run . serve
```

In another terminal:

```shell
# Create
curl -X POST http://localhost:8000/api/posts \
  -H "Content-Type: application/json" -H "Accept: application/json" \
  -d '{"title": "Hello", "body": "First post"}'

# List
curl http://localhost:8000/api/posts

# Show
curl http://localhost:8000/api/posts/1

# Update
curl -X PUT http://localhost:8000/api/posts/1 \
  -H "Content-Type: application/json" -H "Accept: application/json" \
  -d '{"title": "Hello again", "body": "Edited", "published": true}'

# Delete
curl -X DELETE http://localhost:8000/api/posts/1 -H "Accept: application/json"
```

What you get back:

| Request | Status | Body |
|---|---|---|
| Create | `201` | `{"id": 1, "title": "Hello", "body": "First post", "published": false, "created_at": "...", "updated_at": "..."}` |
| Create with an empty title | `422` | `{"errors": {"title": ["The title field is required."], "body": ["The body field is required."]}, "message": "The title field is required. (and 1 more error)"}` |
| List | `200` | `[{"id": 1, ...}]` |
| Show | `200` | `{"id": 1, ...}` |
| Update | `200` | `{"id": 1, "title": "Hello again", "published": true, ...}` |
| Delete | `200` | `{"message": "Post deleted."}` |
| Show a deleted post | `404` | `{"message": "db: no row in posts matched the query"}` |

## Docker

A complete example, step by step: a new application running in Docker with its own MySQL, where the server restarts when you save a file.

### 1. Create the application

```shell
laravel new example-app --go
cd example-app
laravel-structure
```

### 2. Add `Dockerfile`

Create `Dockerfile` in the application folder. It has two targets: `dev`, which runs your code with `npm run dev`, and `production`, for your server. Use the Go version in your `go.mod` in both `FROM golang` lines.

```dockerfile
# ---------- dev ----------
FROM golang:1.27-bookworm AS dev

COPY --from=node:22-bookworm-slim /usr/local/bin/node /usr/local/bin/node
COPY --from=node:22-bookworm-slim /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && ln -s /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

# Run as your user (1000), so files that `laravel make:*` creates belong to you.
RUN useradd --uid 1000 --create-home dev \
    && mkdir -p /home/dev/go /home/dev/.cache \
    && chown -R dev:dev /home/dev
ENV GOPATH=/home/dev/go \
    GOCACHE=/home/dev/.cache/go-build

# `laravel dev` runs the server, the queue and Vite. Every other `laravel` command runs the
# application's own commands: `laravel migrate`, `laravel make:model Post`, ...
RUN printf '%s\n' '#!/bin/sh' \
    'if [ "$1" = dev ] && [ "$$" != 1 ]; then' \
    '  echo "laravel dev is already running: the container started it. See docker compose logs -f"; exit 0' \
    'fi' \
    'if [ "$1" = dev ]; then' \
    '  exec npx concurrently --kill-others --names server,queue,vite "npm run dev:server" "npm run dev:queue" "npm run dev:vite -- --host 0.0.0.0"' \
    'fi' \
    'exec go run . "$@"' > /usr/local/bin/laravel \
    && chmod +x /usr/local/bin/laravel

USER dev
WORKDIR /app
EXPOSE 8000 5173
CMD ["laravel", "dev"]

# ---------- production ----------
FROM node:22-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server .

FROM debian:bookworm-slim AS production
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /server /app/server
COPY --from=assets /src/public /app/public
COPY storage /app/storage
RUN printf '#!/bin/sh\nexec /app/server "$@"\n' > /usr/local/bin/laravel && chmod +x /usr/local/bin/laravel
EXPOSE 8000
CMD ["/app/server", "serve", "--host", "0.0.0.0", "--port", "8000"]
```

### 3. Add `docker-compose.yml`

Create `docker-compose.yml`: the application, and a MySQL database.

```yaml
services:
  app:
    build:
      context: .
      target: dev
    container_name: example_app
    env_file:
      - .env
    environment:
      SERVER_HOST: 0.0.0.0
      SERVER_PORT: 8000
    volumes:
      - .:/app
      - go:/home/dev/go
      - gocache:/home/dev/.cache
    ports:
      - "127.0.0.1:8000:8000"
      - "127.0.0.1:5173:5173"
    depends_on:
      - mysql
    restart: unless-stopped

  mysql:
    image: mysql:8.0
    environment:
      MYSQL_DATABASE: example_app
      MYSQL_USER: example
      MYSQL_PASSWORD: secret
      MYSQL_ROOT_PASSWORD: secret
    volumes:
      - mysql:/var/lib/mysql
    restart: unless-stopped

volumes:
  go:
  gocache:
  mysql:
```

### 4. Add `.dockerignore`

Create `.dockerignore`, so the build doesn't copy what it rebuilds itself:

```text
node_modules
public/build
public/hot
storage/framework/air
storage/framework/air-queue
.env
.git
```

### 5. Set the database in `.env`

Replace the `DATABASE_URL` line with the database from `docker-compose.yml`. `DB_HOST` is the service's name, `mysql`:

```dotenv
DB_CONNECTION=mysql
DB_HOST=mysql
DB_PORT=3306
DB_DATABASE=example_app
DB_USERNAME=example
DB_PASSWORD=secret
```

Then run the tool, so it turns on the MySQL driver:

```shell
laravel-structure
```

### 6. Edit `vite.config.ts`

Add the `hmr` line under `server`, so the browser loads Vite from `localhost`:

```ts
server: {
    host: 'localhost',
    hmr: { host: 'localhost' },
    // ...
},
```

### 7. Start it

```shell
docker compose up -d
```

The first time, this builds the image and downloads the Go modules, which takes a few minutes. Watch it with:

```shell
docker compose logs -f app
```

It's ready when you see ``Server running at `http://[::]:8000` ``. Until you create the tables in the next step, the queue logs that the `jobs` table doesn't exist; that's expected.

### 8. Create the tables

```shell
docker compose exec app laravel migrate
```

### 9. Open it

Open http://127.0.0.1:8000. Change a file in `app/` or `routes/` and save: the server restarts by itself.

### 10. Run commands

Inside the container, the `laravel` command runs your application's commands, as `php artisan` does:

```shell
docker compose exec app laravel make:model Post
docker compose exec app laravel migrate:rollback
docker compose exec app laravel migrate:fresh
```

Or open a shell in the container and type them there:

```shell
docker compose exec app bash
laravel make:model Post
```

The files that `make:*` creates appear in your application folder, and belong to you. The container already runs `laravel dev`; don't run it again inside.

### 11. Stop it

```shell
docker compose down
```

Next time, `docker compose up -d` starts in seconds.

With the older Compose, write `docker-compose` instead of `docker compose`.

### Other setups

**Another port.** Change both numbers of the first port, and `SERVER_PORT`:

```yaml
    environment:
      SERVER_PORT: 8090
    ports:
      - "127.0.0.1:8090:8090"
```

**A database that already runs in Docker.** Leave out the `mysql` service and `depends_on`, and join that database's network instead. `DB_HOST` is then the database container's name:

```yaml
services:
  app:
    # ...
    networks:
      - my-network

networks:
  my-network:
    external: true
```

**Production.** Build the `production` target, which holds only the server and its files, about 125 MB:

```shell
docker build -t example-app .
docker run -d --env-file .env -e APP_ENV=production -e APP_URL=https://example.com -p 8000:8000 example-app
```

In production, set `APP_URL` to the address the site is served on, as in Laravel PHP: Laravel for Go answers `400 Bad Request` to a request for another host. Run commands with `docker exec <container> laravel migrate --force`.

## Links

- [Laravexa](https://laravexa.com/): a software company.
- [Lighthouse ERP](https://lighthouse-erp.com/): an ERP system.

## License

MIT. See [LICENSE](LICENSE).
