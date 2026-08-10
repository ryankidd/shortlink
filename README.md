# shortlink

A URL shortener with a Go API, Postgres persistence, and a React frontend.

## Architecture

- `cmd/shortlinkd` — HTTP server entrypoint.
- `internal/server` — the API handlers.
- `internal/store` — the `Store` interface, with an in-memory implementation
  and a Postgres one (embedded SQL migrations, applied automatically on
  startup).
- `frontend` — a Vite + React + TS single-page app: a form to create links
  and a list of the links you've created, with live stats. There's no
  list-all-links endpoint, so the frontend tracks the codes it's created in
  `localStorage` and looks up each one's stats individually.

The frontend talks to the API directly from the browser (no reverse proxy),
so the two need to agree on origins: the backend's `ALLOWED_ORIGIN` must
match wherever the frontend is served from, and the frontend is built with
`VITE_API_BASE_URL` pointing at the backend.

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

The simplest way to run the whole stack — Postgres, the API, and the
frontend — is Docker Compose:

```sh
docker compose up --build
```

This serves the frontend at `http://localhost:5173` and the API at
`http://localhost:8080`, wired to talk to each other and to a Postgres
instance that persists to a named volume.

### Running the API on its own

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

### Running the frontend on its own

```sh
cd frontend
npm install
npm run dev
```

Set `VITE_API_BASE_URL` (defaults to `http://localhost:8080`) if the API
isn't running on the default port.

## Test

```sh
go test ./...
```

The Postgres store tests are skipped unless `DATABASE_URL` is set. With a
database running (`docker compose up -d postgres`), point the tests at it:

```sh
DATABASE_URL=postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable go test ./...
```

Frontend build, lint, and typecheck:

```sh
cd frontend
npm run build   # runs tsc -b, then vite build
npm run lint
```
