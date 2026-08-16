# Personal Blog API

A Gin + SQLite HTTP API for a personal blog. It supports article CRUD,
publishing, unpublishing, tag filtering, keyword search, and pagination.

## Requirements

- Go 1.26+
- SQLite (provided by `modernc.org/sqlite`, so no CGO is required)

## Layout

```text
cmd/server/main.go
internal/config
internal/model
internal/repository
internal/service
internal/handler
internal/router
internal/middleware
migrations
```

## Run

```sh
go run ./cmd/server
```

The default HTTP port is `18006`. Override it with `PORT`; override the SQLite
path with `DB_PATH`.

## API

| Method | Path | Description |
| --- | --- | --- |
| GET | `/healthz` | Health check |
| GET | `/api/v1/articles` | List articles with pagination, tag, and title keyword filters |
| GET | `/api/v1/articles/:id` | Get one article |
| POST | `/api/v1/articles` | Create an article |
| PUT | `/api/v1/articles/:id` | Update title, summary, content, and tags |
| DELETE | `/api/v1/articles/:id` | Delete an article |
| POST | `/api/v1/articles/:id/publish` | Publish a draft article |
| POST | `/api/v1/articles/:id/unpublish` | Return a published article to draft |

List query parameters:

- `page` defaults to `1`
- `page_size` defaults to `10`
- `tag` matches an exact tag
- `keyword` performs a case-insensitive title substring search

## Test

```sh
go test ./...
```
