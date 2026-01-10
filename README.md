# Readwise (Kindle highlights importer)

Lightweight Go service to import highlights from Kindle extract JSON files, store books, users and highlights in PostgreSQL, and expose a small API.

**Contents**
- Overview
- Requirements
- Quick start
- Environment variables
- Database migrations
- API endpoints
- Notes

## Overview

This project parses Kindle export JSON files, creates a `books` record (if missing), verifies the `users` record, and stores parsed `highlights` linked to the user and book.

## Requirements

- Go 1.20+
- PostgreSQL (tested locally)
- `goose` for running migrations (used in `main.go` via pressly/goose)

## Quick start

1. Copy or create a `.env` file at the project root (example below).
2. Create the database `readwise` in PostgreSQL and make sure credentials match the `.env` values.
3. Run the app (it will apply migrations on startup):

```bash
export DB_NAME=readwise DB_USER=postgres DB_PASSWORD=postgres DB_PORT=5432 DB_HOST=localhost ENABLE_SSL_MODE=false
export HTTP_PORT=8080
go run ./main.go
```

## Environment variables

Provide these (or use `.env`):

- `HTTP_PORT` (e.g. `8080`)
- `DB_NAME`
- `DB_USER`
- `DB_PASSWORD`
- `DB_PORT`
- `DB_HOST`
- `ENABLE_SSL_MODE` (true/false)

Example `.env` (already present in repo):

```
HTTP_PORT=8080
DB_NAME=readwise
DB_USER=postgres
DB_PASSWORD=postgres
DB_PORT=5432
DB_HOST=localhost
ENABLE_SSL_MODE=false
```

## Database migrations

Migration files are under `sql/schema/`. The app runs `goose.Up(...)` on startup.

Ensure migrations have been applied (or let the app apply them):

```bash
# run goose manually if desired
goose postgres "postgres://postgres:postgres@localhost:5432/readwise?sslmode=disable" up
```

## API endpoints

- `POST /api/v1/users/{userID}/parse-kindle-file`
  - Multipart form with `file` field containing the Kindle JSON.
  - The JSON must contain book and highlights data. The parser accepts several key casings and common misspellings of `highlights`.

Example minimal JSON accepted by the parser:

```json
{
  "asin": "B08GO12345",
  "title": "Mastering Go Programming",
  "authors": "Author Name",
  "highlights": [
    { "text": "Some highlight", "location": {"url":"loc_1"}, "note":"" }
  ]
}
```

To test with `psql` after upload, verify rows:

```bash
# check books
PGPASSWORD=postgres psql -h localhost -U postgres -d readwise -c "SELECT id,isbn,title FROM books;"

# check highlights
PGPASSWORD=postgres psql -h localhost -U postgres -d readwise -c "SELECT id,text,book_id,user_id,created_at FROM highlights;"
```

## Notes & troubleshooting

- The service validates that the `users` row exists before inserting highlights. Create a user first (or add a migration to seed users).
- If highlights do not appear after upload:
  - Confirm the uploaded JSON field names match the parser (the code supports several casings and some misspellings).
  - Check the server logs — the service logs detailed insertion errors and parsing issues to the terminal.
  - Confirm foreign key constraints: the `users` and `books` rows must exist and have valid UUIDs.

## Contributing

Make changes, run `go build` and add tests where appropriate. Open a PR with a clear description.

---
Files of interest:

- `main.go` — app entry and migration runner
- `api.go` — API server wiring
- `service.go` — parsing and data creation logic
- `store.go` — DB access layer
- `types.go` — data structures and JSON parsing
