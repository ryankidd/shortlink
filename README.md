# shortlink

A small URL shortener service.

## API

`POST /links` — create a short link. Pass `code` to request a specific
alias (1-32 characters, letters/digits/`_`/`-`); omit it for a random one.
A taken code returns `409`.

```sh
curl -X POST localhost:8080/links -d '{"url":"https://example.com/some/page"}'
# {"code":"aB3xY9","url":"https://example.com/some/page"}

curl -X POST localhost:8080/links -d '{"url":"https://example.com/some/page","code":"my-page"}'
# {"code":"my-page","url":"https://example.com/some/page"}
```

`GET /{code}` — redirect to the original URL, or `404` if the code is
unknown.

`GET /links/{code}/stats` — usage counters for a link.

```sh
curl localhost:8080/links/aB3xY9/stats
# {"code":"aB3xY9","url":"https://example.com/some/page","created_at":"2024-05-01T12:00:00Z","hit_count":2,"last_accessed_at":"2024-05-01T12:05:00Z"}
```

`last_accessed_at` is omitted until the link has been resolved at least
once.

## Run

```sh
go run ./cmd/shortlinkd
```

Listens on `:8080` by default; override with the `PORT` environment
variable. Without a `DATABASE_URL`, links are stored in memory and lost on
restart.

To persist links in Postgres, set `DATABASE_URL` to a connection string
(schema migrations run automatically on startup):

```sh
export DATABASE_URL=postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable
go run ./cmd/shortlinkd
```

Or run the whole stack with Docker Compose:

```sh
docker compose up
```

## Test

```sh
go test ./...
```

The Postgres store tests are skipped unless `DATABASE_URL` is set. With a
database running (`docker compose up -d postgres`), point the tests at it:

```sh
DATABASE_URL=postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable go test ./...
```
