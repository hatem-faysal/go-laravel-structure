# Changelog

## 0.1.1

- The files the tool installs (`config/database.go`, `app/Console/Commands/`) are formatted as `gofmt` formats them, so `gofmt -l .` stays empty. Running the tool again updates the files 0.1.0 installed, unless you edited them.
- README: a page with a view, as Blade does in Laravel PHP.

## 0.1.0

The first release: everything [cargo-laravel-structure](https://github.com/hatem-faysal/cargo-laravel-structure) 0.7.0 does for Laravel for Rust, for Laravel for Go.

- The Laravel PHP folders: `handlers/` → `app/Http/Controllers/`, `models/` → `app/Models/`, `commands/` → `app/Console/Commands/`, and `events/`, `listeners/`, `jobs/`, `services/` under `app/`. Every import is updated.
- The database set in `.env` as in Laravel PHP, with `DB_CONNECTION`, `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME` and `DB_PASSWORD`. The matching driver is turned on in `bootstrap/app.go`.
- `make:model`, `make:controller` (with `--model`), `make:request`, `make:middleware` and `make:rollback`.
- `migrate:rollback`, with `--step`, `--batch`, `--database` and `--force`. The migrations `laravel new` writes get their rollback.
- Safe to run: `--dry-run` prints the diff of every change, a second run does nothing, a file in the way stops the run before anything changes, installed files you edited are kept, and if the build fails, every file goes back as it was.
