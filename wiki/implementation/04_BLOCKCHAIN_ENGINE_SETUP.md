# Feature 04 — Blockchain Engine Setup

## 1. Objective

Initialize a reusable Go blockchain management engine with a private, authenticated REST API. Learn the Go service foundation before introducing Docker or Fabric operations.

## 2. Dependencies

- Feature 01 completed (required by the roadmap); Features 02 and 03 also completed as confirmed by the developer.
- Linux development host and existing SupplierTrust monorepo.
- A supported Go release, at least Go 1.22 for method-aware HTTP routing. Prefer a currently supported release from https://go.dev/doc/install and record the actual version in `go.mod`.

## 3. Expected Outcome

A standalone Go process listening on loopback, with an authenticated `GET /health` endpoint, JSON responses, validated configuration, structured logs, graceful shutdown and automated tests. NestJS remains responsible for business workflows, logical CQRS, PostgreSQL and application authorization. Go executes authorized infrastructure operations; Fabric policies remain authoritative. No Docker SDK, Fabric SDK, blockchain nodes, database access or background worker is added here.

The Go standard library is sufficient for this feature. The proposed module path is `supplier-trust/engine` (local module, no publishing required); if a canonical repository module path is preferred, decide before initialization. The proposed local engine port is 8081, distinct from NestJS port 3000. The API uses a shared bearer token for local service authentication; production TLS and secret distribution must be addressed before remote exposure.

## 4. Implementation Phases

Complete one phase at a time. Verify it and confirm before continuing. Commands are run from the repository root unless explicitly stated. Do not create a nested Git repository.

### Phase 01 — Verify the Go Development Environment

Purpose: Confirm the compiler and tools are available.

```bash
go version
go env GOOS GOARCH GOMOD
```

Go compiles packages into a native executable. `go.mod` identifies a module, which is a collection of related packages. `go env` reports the toolchain environment. If Go is missing, follow the official installation instructions for your Linux architecture. Do not overwrite an existing installation without checking it first.

Verification: `go version` reports a supported release (at least 1.22), and GOOS is linux. Record the version. No Git commit is needed.

### Phase 02 — Initialize the Go Module

Purpose: Establish the engine's independent dependency boundary.

```bash
mkdir -p blockchain/engine
cd blockchain/engine
go mod init supplier-trust/engine
cat go.mod
```

If `go.mod` already exists, inspect it instead of initializing again. The module path is the prefix for imports within the engine. No `go.sum` is needed until dependencies require it.

Verification: `go env GOMOD` points to `blockchain/engine/go.mod` and `go.mod` contains the chosen module path and Go version.

Git commit (from repository root):

```bash
git add blockchain/engine/go.mod
git commit -m "chore: initialize blockchain engine Go module"
```

### Phase 03 — Establish the Initial Engine Structure

Purpose: Create a runnable entry point using conventional Go layout.

From `blockchain/engine/`:

```bash
mkdir -p cmd/server
```

Create `cmd/server/main.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("SupplierTrust blockchain engine")
}
```

`package main` is executable; `func main()` is its entry point. `cmd/server` is a common convention for executable commands. `internal` is a Go-enforced import boundary; packages will be added there as needed. Do not create empty future packages.

```bash
gofmt -w cmd/server/main.go
go run ./cmd/server
```

Verification: the message is printed and the process exits successfully. Remove `blockchain/.gitkeep` if it still exists (it is no longer needed).

Git commit (root): stage `blockchain/engine/cmd/server/main.go` and the placeholder removal if applicable; commit `chore: establish blockchain engine entry point`.

### Phase 04 — Configure Environment Variables

Purpose: Validate engine settings without hardcoding secrets.

Keep the existing root `.env` and `.env.example`. Append the following to `.env.example` without changing NestJS or PostgreSQL settings:

```dotenv
# Blockchain engine (local development)
ENGINE_PORT=8081
ENGINE_API_TOKEN=replace-with-generated-token
```

Append equivalent settings to the real root `.env`, using a unique token generated with `openssl rand -hex 32`. Keep `.env` ignored and permission 600. Do not commit or print the real token. The engine reads process environment variables; it does not add a dotenv dependency. For local development, use the shell launch command below. The root `.env` must be trusted and shell-compatible for this approach; dotenv syntax is not always shell syntax. If existing values are not shell-compatible, export just the engine variables manually instead. Do not source untrusted files.

From `blockchain/engine/`, create `internal/config/config.go`:

```go
package config

import (
    "fmt"
    "os"
    "strconv"
    "strings"
)

type Config struct {
    Port int
    Token string
}

func Load() (Config, error) {
    port := 8081
    if value := os.Getenv("ENGINE_PORT"); value != "" {
        parsed, err := strconv.Atoi(value)
        if err != nil || parsed < 1 || parsed > 65535 {
            return Config{}, fmt.Errorf("ENGINE_PORT must be between 1 and 65535")
        }
        port = parsed
    }
    token := os.Getenv("ENGINE_API_TOKEN")
    if len(token) < 32 || strings.ContainsAny(token, " \t\r\n") || token == "replace-with-generated-token" {
        return Config{}, fmt.Errorf("ENGINE_API_TOKEN must be a non-placeholder token of at least 32 characters without whitespace")
    }
    return Config{Port: port, Token: token}, nil
}
```

Create `internal/config/config_test.go`:

```go
package config

import (
    "strings"
    "testing"
)

func TestLoad(t *testing.T) {
    t.Setenv("ENGINE_PORT", "")
    t.Setenv("ENGINE_API_TOKEN", strings.Repeat("a", 64))
    cfg, err := Load()
    if err != nil || cfg.Port != 8081 {
        t.Fatalf("expected default port, got error %v", err)
    }
    t.Setenv("ENGINE_PORT", "invalid")
    if _, err := Load(); err == nil {
        t.Fatal("expected invalid port error")
    }
    t.Setenv("ENGINE_PORT", "8081")
    t.Setenv("ENGINE_API_TOKEN", "")
    if _, err := Load(); err == nil {
        t.Fatal("expected missing token error")
    }
}
```

A struct groups related values; returning `(Config, error)` makes configuration failure explicit. `t.Setenv` restores environment variables after the test. Do not log the configuration struct because it contains a secret.

Verification (engine directory):

```bash
gofmt -w internal/config
go test ./internal/config
```

From root, `git check-ignore .env` must print `.env`; `git ls-files .env` must print nothing. Commit `.env.example` and `blockchain/engine/internal/config` with `feat: configure blockchain engine environment`.

### Phase 05 — Implement the Internal REST API Server

Purpose: Build a runnable private HTTP server and JSON routing foundation.

From `blockchain/engine/`:

```bash
mkdir -p internal/api internal/health
```

Create `internal/api/response.go`:

```go
package api

import (
    "encoding/json"
    "net/http"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(body)
}
```

Create `internal/health/handler.go`:

```go
package health

type Response struct {
    Status string `json:"status"`
}

func Check() Response {
    return Response{Status: "ok"}
}
```

The health package returns a typed result; the API package owns HTTP encoding. Despite the filename, `Check` is a simple health function, not an HTTP handler. It checks process responsiveness only, not Docker or Fabric readiness.

Create `internal/api/router.go`:

```go
package api

import (
    "net/http"
    "supplier-trust/engine/internal/health"
)

func NewRouter() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, health.Check())
    })
    return mux
}
```

Replace `cmd/server/main.go`:

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "supplier-trust/engine/internal/api"
    "supplier-trust/engine/internal/config"
)

func main() {
    if err := run(); err != nil {
        slog.Error("engine stopped", "error", err)
        os.Exit(1)
    }
}

func run() error {
    cfg, err := config.Load()
    if err != nil { return err }
    server := &http.Server{
        Addr: fmt.Sprintf("127.0.0.1:%d", cfg.Port),
        Handler: api.NewRouter(),
        ReadHeaderTimeout: 5*time.Second,
        ReadTimeout: 10*time.Second,
        WriteTimeout: 15*time.Second,
        IdleTimeout: 60*time.Second,
    }
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()
    result := make(chan error, 1)
    go func() { result <- server.ListenAndServe() }()
    slog.Info("engine starting", "address", server.Addr)
    select {
    case err := <-result:
        if errors.Is(err, http.ErrServerClosed) { return nil }
        return err
    case <-ctx.Done():
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()
        if err := server.Shutdown(shutdownCtx); err != nil { return err }
        if err := <-result; !errors.Is(err, http.ErrServerClosed) { return err }
        slog.Info("engine stopped gracefully")
        return nil
    }
}
```

`ServeMux` maps method and path to a handler. The server uses timeouts to limit stalled requests. A goroutine runs the listener while the main flow waits for a shutdown signal or listener error. `Shutdown` allows in-flight requests to finish within a deadline. Long-running provisioning will be handled later through jobs, not by increasing HTTP timeouts indiscriminately.

Verification: format and test from engine directory, then launch from repository root:

```bash
# In blockchain/engine/
gofmt -w cmd internal
go test ./...
```

```bash
# In repository root, trusted shell-compatible .env only
( set -a; . ./.env; set +a; cd blockchain/engine; go run ./cmd/server )
```

In another terminal, `curl -i http://127.0.0.1:8081/health` returns HTTP 200 and `{"status":"ok"}`. Stop with Ctrl+C. This intermediate endpoint is unauthenticated; keep it loopback-only and do not expose it. Authentication is the next phase.

Commit the new API/health files and main.go: `feat: implement internal HTTP server`.

### Phase 06 — Protect the Internal API

Purpose: Require a service credential for all registered engine endpoints.

Create `internal/security/auth.go` (create the directory first):

```go
package security

import (
    "crypto/subtle"
    "net/http"
)

func RequireToken(token string, next http.Handler) http.Handler {
    expected := []byte("Bearer " + token)
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), expected) != 1 {
            w.Header().Set("Content-Type", "application/json")
            w.Header().Set("WWW-Authenticate", "Bearer")
            w.WriteHeader(http.StatusUnauthorized)
            _, _ = w.Write([]byte("{\"error\":\"unauthorized\"}\n"))
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

In `internal/api/router.go`, import `supplier-trust/engine/internal/security`, change `NewRouter()` to `NewRouter(token string)` and replace `return mux` with `return security.RequireToken(token, mux)`. In `main.go`, change `api.NewRouter()` to `api.NewRouter(cfg.Token)`.

Middleware wraps a handler and checks credentials before forwarding the request. This is service authentication, not user authorization or Fabric administrator authorization. Keep the token server-side; never send it to Next.js or include it in public Swagger documentation. Loopback HTTP is only for local development; TLS is required for remote transport. Do not log authorization headers.

Create `internal/security/auth_test.go`:

```go
package security

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestRequireToken(t *testing.T) {
    handler := RequireToken("test-token", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusNoContent)
    }))
    for _, tc := range []struct{ header string; status int }{
        {"", 401}, {"Bearer wrong", 401}, {"Bearer test-token", 204},
    } {
        req := httptest.NewRequest(http.MethodGet, "/health", nil)
        req.Header.Set("Authorization", tc.header)
        rec := httptest.NewRecorder()
        handler.ServeHTTP(rec, req)
        if rec.Code != tc.status { t.Errorf("got %d, want %d", rec.Code, tc.status) }
    }
}
```

Create `internal/api/router_test.go`:

```go
package api

import (
    "encoding/json"
    "net/http/httptest"
    "testing"
)

func TestRouter(t *testing.T) {
    router := NewRouter("test-token")
    for _, tc := range []struct{ method, path, token string; status int }{
        {"GET", "/health", "test-token", 200},
        {"GET", "/health", "", 401},
        {"POST", "/health", "test-token", 405},
        {"GET", "/missing", "test-token", 404},
    } {
        req := httptest.NewRequest(tc.method, tc.path, nil)
        if tc.token != "" { req.Header.Set("Authorization", "Bearer "+tc.token) }
        rec := httptest.NewRecorder()
        router.ServeHTTP(rec, req)
        if rec.Code != tc.status { t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, rec.Code, tc.status) }
        if tc.status == 200 {
            var body struct{ Status string `json:"status"` }
            if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != "ok" { t.Fatal("invalid health response") }
        }
    }
}
```

Verification: `gofmt -w cmd internal`, `go test ./...`. Restart server as in Phase 05. Missing or invalid credentials must return 401. For a valid request, from root in a separate terminal use a trusted shell-compatible `.env`:

```bash
( set -a; . ./.env; set +a; printf 'header = "Authorization: Bearer %s"\n' "$ENGINE_API_TOKEN" | curl --config - -i http://127.0.0.1:8081/health )
```

The token is passed via stdin rather than a curl command-line argument. Expected HTTP 200 and `{"status":"ok"}`. Commit `feat: authenticate internal blockchain engine API`.

### Phase 07 — Verify the Blockchain Engine Foundation

Purpose: Confirm the engine builds, tests and runs as a standalone service.

From `blockchain/engine/`:

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./...
```

Optionally run `go test -race ./...` if the local toolchain supports the race detector. `go build ./...` checks compilation without leaving a server binary in the repository. Verify the authenticated endpoint, wrong-token response, and Ctrl+C shutdown. Verify that a second server on the same port exits with a listener error. Confirm NestJS health and Swagger still work independently; no NestJS engine client is required yet.

API contract for later NestJS integration:

| Method | Path | Authentication | Success |
| --- | --- | --- | --- |
| GET | /health | Authorization: Bearer token | 200, JSON status ok |

Missing or invalid credentials return 401 JSON. Authenticated unsupported routes/methods use standard net/http 404/405 responses. The Go API is internal; retain its contract in this guide. NestJS public REST endpoints continue to use Swagger. A separate Go OpenAPI document can be considered when the internal API grows; no extra dependency is needed now.

From root, review `git status --short`, confirm `.env` is not tracked, and stage only intentional changes. Commit any final fixes with `test: verify blockchain engine foundation` if there are changes. Commit this guide with `docs: add blockchain engine setup guide` if not already committed.

## 5. Final Engine Structure

```text
blockchain/engine/
├── cmd/server/main.go
├── internal/
│   ├── api/
│   │   ├── router.go
│   │   ├── response.go
│   │   └── router_test.go
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   ├── health/handler.go
│   └── security/
│       ├── auth.go
│       └── auth_test.go
└── go.mod
```

Future packages `docker`, `fabric`, `provisioning` and `events` will be created only when needed. Avoid generic utility packages, framework-style layers and interfaces without a real consumer. Keep HTTP transport, configuration and infrastructure operations separate. Tests live beside their packages. Use explicit dependencies and pass context to future Docker/Fabric operations. The Go service does not access PostgreSQL directly.

## 6. Completion Criteria

- Go module and conventional entry point established.
- Root environment convention preserved; token never tracked.
- Loopback-only HTTP server with timeouts and graceful shutdown.
- Authenticated health endpoint verified; unauthorized requests rejected.
- Formatting, vet, tests and build pass.
- Existing backend and database structure unchanged.
- All intentional changes committed and developer confirms completion.

## 7. Next Feature

Feature 05 — Docker Integration. Learn Docker Engine Go SDK operations incrementally; do not provision Fabric nodes yet. Feature 06 remains Frontend Setup, and Feature 07 remains Background Job Management.
