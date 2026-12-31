# Assignment 2 — Concurrent Web Server

A concurrent in-memory key-value HTTP server written using only the Go standard library (`net/http`, `sync`, `sync/atomic`, `encoding/json`, `os/signal`, `context`). Requires Go 1.22+ for method and path wildcard routing (`GET /data/{key}`).

## How to Run

Start the server (with race detector recommended):
```bash
go run -race .
```

The server listens on `http://localhost:8080`.

In a second terminal, run the load generator:
```bash
go run ./cmd/load
```

## Sample `curl` Session

```bash
# Create a key-value pair (201 Created)
$ curl -i -X POST localhost:8080/data -d '{"key":"k1","value":"v1"}'
HTTP/1.1 201 Created
Content-Type: application/json
{"key":"k1","value":"v1"}

# Missing value (400 Bad Request)
$ curl -i -X POST localhost:8080/data -d '{"key":"k2"}'
HTTP/1.1 400 Bad Request
Content-Type: application/json
{"error":"key and value are required"}

# Get all pairs (200 OK)
$ curl -i localhost:8080/data
HTTP/1.1 200 OK
Content-Type: application/json
{"k1":"v1"}

# Get a single key (200 OK)
$ curl -i localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
{"key":"k1","value":"v1"}

# Get a missing key (404 Not Found)
$ curl -i localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json
{"error":"key k9 not found"}

# Wrong method (405 Method Not Allowed)
$ curl -i -X PUT localhost:8080/data
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
Content-Type: application/json
{"error":"method not allowed"}

# Delete a key (200 OK)
$ curl -i -X DELETE localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
{"message":"key k1 deleted"}

# Server stats (200 OK)
$ curl -i localhost:8080/stats
HTTP/1.1 200 OK
Content-Type: application/json
{"requests":8,"keys":0,"uptime_seconds":12}
```

## Testing Concurrency & Race Safety

1. Start the server with `go run -race .`.
2. Send several parallel `curl` requests:
   ```bash
   for i in $(seq 1 10); do
     curl -s -X POST localhost:8080/data -d "{\"key\":\"k$i\",\"value\":\"v$i\"}" &
   done
   wait
   ```
3. Run the load generator (`go run ./cmd/load`), which spawns 50 goroutines × 20 `POST /data` requests (1000 total).
4. Verify that `/stats` reports `1001` requests (1000 POST + 1 GET `/stats`) and the terminal shows zero `WARNING: DATA RACE` messages.
