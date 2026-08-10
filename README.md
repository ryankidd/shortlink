# shortlink

A small URL shortener service.

## API

`POST /links` — create a short link.

- `code` — request a specific alias (1-32 characters,
  letters/digits/`_`/`-`) instead of a random one. A taken code returns
  `409`.
- `ttl_seconds` — expire the link this many seconds after creation. Omit
  it (or pass `0`) for a link that never expires.

```sh
curl -X POST localhost:8080/links -d '{"url":"https://example.com/some/page"}'
# {"code":"aB3xY9","url":"https://example.com/some/page"}

curl -X POST localhost:8080/links -d '{"url":"https://example.com/some/page","code":"my-page","ttl_seconds":3600}'
# {"code":"my-page","url":"https://example.com/some/page","expires_at":"2024-05-01T13:00:00Z"}
```

`GET /{code}` — redirect to the original URL, or `404` if the code is
unknown or has expired.

`GET /links/{code}/stats` — usage counters for a link.

```sh
curl localhost:8080/links/aB3xY9/stats
# {"code":"aB3xY9","url":"https://example.com/some/page","created_at":"2024-05-01T12:00:00Z","hit_count":2,"last_accessed_at":"2024-05-01T12:05:00Z"}
```

`expires_at` and `last_accessed_at` are omitted unless a TTL was set or
the link has been resolved at least once, respectively. An expired link
returns `404` here too.

## Run

```sh
go run ./cmd/shortlinkd
```

Listens on `:8080` by default; override with the `PORT` environment
variable. Without a `DATABASE_URL`, links are stored in memory and lost on
restart. Set `ALLOWED_ORIGIN` to enable CORS for a frontend served from a
different origin (e.g. `http://localhost:5173` in dev).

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
