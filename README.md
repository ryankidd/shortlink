# shortlink

A small URL shortener service.

## API

`POST /links` — create a short link.

```sh
curl -X POST localhost:8080/links -d '{"url":"https://example.com/some/page"}'
# {"code":"aB3xY9","url":"https://example.com/some/page"}
```

`GET /{code}` — redirect to the original URL, or `404` if the code is
unknown.

## Run

```sh
go run ./cmd/shortlinkd
```

Listens on `:8080` by default; override with the `PORT` environment
variable. Links are currently stored in memory and are lost on restart.

## Test

```sh
go test ./...
```
