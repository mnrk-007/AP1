# DECISIONS.md

## Race Experiment Table

| Version | Requests sent | /stats reports | What `-race` or the program printed |
| :--- | :---: | :---: | :--- |
| 1 final code | 1000 | 1001 (1000 POST + 1 GET /stats), keys=1000 | No DATA RACE |
| 2 counter not protected | 1000 | 917 (expected 1001), keys=1000 | WARNING: DATA RACE in countMiddleware (server.go:66) and Stats (server.go:37) |
| 3 store not protected | 1000 (attempted) | not available: the server crashed | WARNING: DATA RACE in Store.Set (store.go:19), then fatal error: concurrent map writes |

## Answers to Prompts

### 1. Race experiment
In the race experiment with `cmd/load/main.go` (50 goroutines sending 20 `POST /data` requests each), the final code reported 1001 requests on `/stats` (1000 POSTs plus 1 `GET /stats`) with no data race. When I removed protection on the request counter (`countMiddleware` and `Stats` in `internal/server/server.go`), `-race` flagged a data race and `/stats` dropped to 917 because concurrent non-atomic increments overwrote each other and updates were lost. When I removed the locks from all methods in `internal/store/store.go`, `-race` reported a data race in `Store.Set` and the server crashed with `fatal error: concurrent map writes`. In my runs the count never came out right while `-race` reported a race, but it is possible: `-race` detects unsynchronized access to the same memory, even if the goroutines happen not to lose an update in that run.

### 2. `RLock` vs `Lock` and `Snapshot` copy
In `internal/store/store.go`, I use `s.mu.RLock()` inside `Get`, `Snapshot`, and `Len` because these methods only read `s.data`, allowing multiple concurrent readers simultaneously. I use `s.mu.Lock()` inside `Set` and `Delete` because they mutate the map and require exclusive access. If `Snapshot()` returned the internal `s.data` map directly instead of a freshly allocated copy (`copyMap`), the caller (such as `json.NewEncoder(w).Encode` in `handleGetAllData`) would read the map after `RUnlock()` while another goroutine could be writing to it in `Set` or `Delete`, causing a data race and potential `fatal error: concurrent map iteration and map write` crash.

### 3. Background worker shutdown
The background worker in `internal/worker/worker.go` listens on a `stopCh` channel inside a `select` loop alongside `ticker.C`. When `main.go` catches `SIGINT` or `SIGTERM` via `signal.NotifyContext`, it calls `w.Stop()`, which closes `stopCh` (guarded by `sync.Once`). The worker wakes up from `select`, runs the deferred `ticker.Stop()`, prints a stop message, and closes `doneCh` via `defer close(w.doneCh)`. `main` waits on `<-doneCh` inside `w.Stop()`. If `main` did not wait, the process could exit immediately while the worker is still running its final log statement or before releasing its ticker.

### 4. Change request: counting 4xx responses in `/stats`
To track how many requests ended with a 4xx status code without breaking the existing middleware pattern, I would add an `errors4xx atomic.Int64` field to `Server` in `internal/server/server.go` and an `Errors4xx int64` field to `model.StatsResponse` in `internal/model/model.go`. Inside `countMiddleware`, I would wrap `http.ResponseWriter` with a small `statusRecorder` struct that records the status code passed to `WriteHeader(code int)` (defaulting to `http.StatusOK`). After `next.ServeHTTP(rec, r)` returns, if `rec.status >= 400 && rec.status < 500`, I would call `s.errors4xx.Add(1)`. Because `atomic.Int64` is used, the new counter is lock-free and safe for concurrent requests.

### 5. Checkpoint
TODO