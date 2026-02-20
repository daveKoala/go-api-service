# go-api-service

Minimal Go API that proxies NASA rover photos JSON from:

`https://rovers.nebulum.one/api/v1/rovers/curiosity/photos`

## Run

```bash
go run ./cmd/api
```

Server listens on `:8080` by default.
Override with:

```bash
ADDR=:9000 go run ./cmd/api
```

### Live Reload (air)

```bash
make dev
```

If `air` is not installed:

```bash
make install-air
```

## Endpoint

```bash
curl "http://localhost:8080/photos"
```

Default behavior:
- Uses `earth_date=2015-6-3` if not provided.
- Passes upstream JSON straight through.

Optional query:

```bash
curl "http://localhost:8080/photos?earth_date=2016-01-01"
```

## Test

```bash
go test ./...
```

## API Docs

Docs are served from the running app at:

```bash
http://localhost:8080/docs/
```

This is an interactive Swagger UI page that reads:
- `/docs/swagger.json`
- `/docs/swagger.yaml`

Regenerate OpenAPI files after changing handler annotations:

```bash
make docs
```

Build with embedded docs:

```bash
make build
```

## User API

Create:

```bash
curl -X POST "http://localhost:8080/user" \
  -H "Content-Type: application/json" \
  -d '{"name":"Dave","email":"dave@example.com","age":41}'
```

Get by ID:

```bash
curl "http://localhost:8080/user/1"
```

Delete by ID:

```bash
curl -i -X DELETE "http://localhost:8080/user/1"
```
