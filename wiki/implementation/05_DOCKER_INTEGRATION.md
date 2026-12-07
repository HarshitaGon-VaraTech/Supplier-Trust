# Feature 05 — Docker Integration

## 1. Overview — Docker Engine Go SDK in simple terms

Docker Engine is the software that actually runs containers. Docker CLI is the terminal tool we use to give it commands, such as `docker run`. Docker Engine API is the communication interface, and the Go SDK is a Go library that calls that interface for us.

```text
Manual:       Developer → Docker CLI → Docker Engine API → Docker Engine
Automated:    Go engine → Go SDK     → Docker Engine API → Docker Engine
```

On Linux, communication usually happens through a Unix socket (`/var/run/docker.sock`). The SDK does not replace Docker; Docker must still be installed and running. Think of the SDK as a remote control for Docker that our Go code can use.

In SupplierTrust, when an administrator requests a peer, NestJS will authorize the request and Go will eventually use the SDK to create the required container, network and volume. Docker Compose remains for predictable application services; the SDK is for dynamically provisioned blockchain resources.

## 2. Objective

Learn and integrate Docker Engine Go SDK operations into the existing Go engine, one resource type at a time. Build a small reusable Docker package, not a general-purpose Docker management platform.

## 3. Dependencies and expected outcome

- Feature 04 completed; use the actual updated `04_BLOCKCHAIN_ENGINE_SETUP.md` as the baseline.
- Linux host with Docker Engine running and a supported Go toolchain compatible with the selected SDK.
- Existing `supplier-trust/engine` module, `net/http` server, loopback port 8081, bearer authentication, root environment configuration and graceful shutdown remain intact.
- One reusable SDK client; image, container, network and volume operations verified against a local development daemon; authenticated readiness endpoint; existing health endpoint unchanged.
- No Fabric nodes, generic Docker CRUD REST APIs, database changes, Compose deployment or background jobs in this feature.

## 4. Implementation phases

Work from `blockchain/engine/` unless stated otherwise. Complete and verify one phase before moving on. Run all Docker exercises against a dedicated local development daemon, never a production or shared daemon. Do not run the Go server as root or make the Docker socket world-writable. Access to a rootful Docker daemon is effectively root-level host access.

### Phase 01 — Verify the Docker environment

Purpose: Confirm Docker is installed and accessible to the same account that runs Go.

```bash
go version
docker version
docker context show
docker context inspect "$(docker context show)" --format '{{.Endpoints.docker.Host}}'
docker info --format '{{.ServerVersion}}'
```

Record Go version, Docker server version, API version and socket address. Docker CLI contexts are not automatically inherited by the SDK. Use the actual local Unix socket address in the next phases. If Docker is missing, use the official Linux installation instructions for your distribution: https://docs.docker.com/engine/install/. If permission is denied, review https://docs.docker.com/engine/install/linux-postinstall/ and the security implications of the docker group; rootless Docker is also an option. Do not expose an unauthenticated TCP daemon.

Verification: both client and server appear in `docker version`; `docker info` succeeds without sudo; endpoint is a local Unix socket. No commit required.

### Phase 02 — Select and install the SDK

Purpose: Add the official Go client dependency with a reproducible version.

Docker 29 moved the supported SDK to `github.com/moby/moby/client` and API types to `github.com/moby/moby/api`. The old `github.com/docker/docker` module is deprecated. This guide proposes client v0.6.3, whose API is documented at https://pkg.go.dev/github.com/moby/moby/client@v0.6.3. Do not mix old tutorials with the new method signatures.

Check the toolchain requirement before installation:

```bash
go list -m -json github.com/moby/moby/client@v0.6.3
```

Review `GoVersion`, your installed Go version and the daemon API compatibility. If a Go upgrade or different SDK version is needed, discuss it first; do not silently change the existing toolchain. Check for security fixes before confirming this proposed pin. The SDK negotiates API versions by default, but cannot guarantee compatibility with every older daemon.

```bash
go get github.com/moby/moby/client@v0.6.3
go list -m github.com/moby/moby/client
```

Do not run `go mod tidy` until the SDK is imported in Phase 03, otherwise unused dependencies may be removed. Review `git diff -- go.mod go.sum` and any toolchain changes. Verify `go test ./...` succeeds. Commit `go.mod` and `go.sum` from the repository root with `chore: add Docker Engine Go SDK`.

### Phase 03 — Initialize the Docker client

Purpose: Establish a reusable connection and prove the daemon responds.

```bash
mkdir -p internal/docker
```

Create `internal/docker/client.go`:

```go
package docker

import (
    "context"
    "fmt"
    "strings"

    "github.com/moby/moby/client"
)

type Manager struct {
    cli *client.Client
}

func New(host string) (*Manager, error) {
    if !strings.HasPrefix(host, "unix:///") {
        return nil, fmt.Errorf("Docker host must be a local Unix socket")
    }
    cli, err := client.New(client.WithHost(host))
    if err != nil {
        return nil, fmt.Errorf("create Docker client: %w", err)
    }
    return &Manager{cli: cli}, nil
}

func (m *Manager) Close() error {
    return m.cli.Close()
}

func (m *Manager) Ping(ctx context.Context) error {
    _, err := m.cli.Ping(ctx, client.PingOptions{})
    if err != nil {
        return fmt.Errorf("ping Docker: %w", err)
    }
    return nil
}
```

`Manager` holds one SDK client. Its methods share that client; no interface or factory framework is needed. `New` configures the transport, while `Ping` actually contacts Docker. A context lets callers bound operation duration. Closing the client releases transport resources, not containers.

Create `internal/docker/client_test.go`:

```go
package docker

import (
    "context"
    "os"
    "testing"
    "time"
)

func TestRejectRemoteHost(t *testing.T) {
    if _, err := New("tcp://localhost:2375"); err == nil {
        t.Fatal("expected remote host rejection")
    }
}

func TestDockerPing(t *testing.T) {
    host := os.Getenv("DOCKER_TEST_HOST")
    if host == "" {
        t.Skip("set DOCKER_TEST_HOST to run local Docker integration tests")
    }
    m, err := New(host)
    if err != nil { t.Fatal(err) }
    defer m.Close()
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := m.Ping(ctx); err != nil { t.Fatal(err) }
}
```

```bash
go fmt ./...
go mod tidy
go test ./...
DOCKER_TEST_HOST=unix:///var/run/docker.sock go test -v ./internal/docker -run '^TestDockerPing$' -count=1
```

Replace the example socket with the one verified in Phase 01. The explicit integration test must PASS, not SKIP. Commit `internal/docker` and dependency files with `feat: initialize Docker client`.

### Phase 04 — Implement image management

Purpose: Download and inspect a container image. An image is a template; a container is a running or stopped instance of it.

Create `internal/docker/image.go`:

```go
package docker

import (
    "context"
    "fmt"
    "github.com/moby/moby/client"
)

func (m *Manager) PullImage(ctx context.Context, ref string) error {
    stream, err := m.cli.ImagePull(ctx, ref, client.ImagePullOptions{})
    if err != nil { return fmt.Errorf("pull image: %w", err) }
    defer stream.Close()
    if err := stream.Wait(ctx); err != nil {
        return fmt.Errorf("complete image pull: %w", err)
    }
    return nil
}

func (m *Manager) InspectImage(ctx context.Context, ref string) error {
    _, err := m.cli.ImageInspect(ctx, ref)
    if err != nil { return fmt.Errorf("inspect image: %w", err) }
    return nil
}
```

Pulling is a streaming operation. Wait for completion and check the stream error; a successful initial HTTP response alone does not prove the image downloaded. Close the stream. For this exercise inspection only checks existence; return metadata later when a feature needs it.

Create `internal/docker/image_test.go`:

```go
package docker

import (
    "context"
    "os"
    "testing"
    "time"
)

const demoImage = "docker.io/library/alpine:3.22"

func testManager(t *testing.T) *Manager {
    t.Helper()
    host := os.Getenv("DOCKER_TEST_HOST")
    if host == "" { t.Skip("local Docker integration test is opt-in") }
    m, err := New(host)
    if err != nil { t.Fatal(err) }
    t.Cleanup(func() { if err := m.Close(); err != nil { t.Error(err) } })
    return m
}

func TestImage(t *testing.T) {
    m := testManager(t)
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()
    if err := m.PullImage(ctx, demoImage); err != nil { t.Fatal(err) }
    if err := m.InspectImage(ctx, demoImage); err != nil { t.Fatal(err) }
}
```

The Alpine tag is a small demonstration image, not a Fabric version decision or immutable production pin. Keep the downloaded image cached for later exercises; do not delete shared images.

Verification (use your actual socket for every command below):

```bash
go fmt ./...
DOCKER_TEST_HOST=unix:///var/run/docker.sock go test -v ./internal/docker -run '^TestImage$' -count=1
docker image inspect alpine:3.22 --format '{{.Id}}'
```

Commit `feat: implement Docker image operations`.

### Phase 05 — Implement container management

Purpose: Create, start, inspect, stop and remove an isolated container using Go.

Create `internal/docker/container.go`:

```go
package docker

import (
    "context"
    "github.com/moby/moby/api/types/container"
    "github.com/moby/moby/client"
)

func (m *Manager) CreateContainer(ctx context.Context, name string, cfg *container.Config, host *container.HostConfig) (string, error) {
    result, err := m.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
        Name: name, Config: cfg, HostConfig: host,
    })
    return result.ID, err
}

func (m *Manager) StartContainer(ctx context.Context, id string) error {
    _, err := m.cli.ContainerStart(ctx, id, client.ContainerStartOptions{})
    return err
}

func (m *Manager) InspectContainer(ctx context.Context, id string) (container.InspectResponse, error) {
    result, err := m.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
    return result.Container, err
}

func (m *Manager) StopContainer(ctx context.Context, id string) error {
    seconds := 5
    _, err := m.cli.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: &seconds})
    return err
}

func (m *Manager) RemoveContainer(ctx context.Context, id string) error {
    _, err := m.cli.ContainerRemove(ctx, id, client.ContainerRemoveOptions{})
    return err
}
```

`Config` describes the process inside the container; `HostConfig` describes host-side settings. These internal methods accept SDK types rather than inventing duplicate DTOs. Never expose them directly as arbitrary user-controlled HTTP inputs. Removal is non-forced and does not delete volumes.

Create `internal/docker/container_test.go`:

```go
package docker

import (
    "context"
    "fmt"
    "testing"
    "time"
    "github.com/moby/moby/api/types/container"
)

func demoName(kind string) string {
    return fmt.Sprintf("suppliertrust-demo-%s-%d", kind, time.Now().UnixNano())
}

func TestContainerLifecycle(t *testing.T) {
    m := testManager(t)
    ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
    defer cancel()
    name := demoName("container")
    id, err := m.CreateContainer(ctx, name, &container.Config{
        Image: demoImage, Cmd: []string{"sleep", "120"},
        Labels: map[string]string{"suppliertrust.purpose": "sdk-demo"},
    }, &container.HostConfig{NetworkMode: "none"})
    if err != nil { t.Fatal(err) }
    t.Log("created", name, id)
    t.Cleanup(func() {
        cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
        defer cancel()
        if err := m.StopContainer(cleanup, id); err != nil { t.Log(err) }
        if err := m.RemoveContainer(cleanup, id); err != nil { t.Error(err) }
    })
    if err := m.StartContainer(ctx, id); err != nil { t.Fatal(err) }
    info, err := m.InspectContainer(ctx, id)
    if err != nil { t.Fatal(err) }
    if info.State == nil || !info.State.Running { t.Fatal("container is not running") }
    if err := m.StopContainer(ctx, id); err != nil { t.Fatal(err) }
    info, err = m.InspectContainer(ctx, id)
    if err != nil { t.Fatal(err) }
    if info.State == nil || info.State.Running { t.Fatal("container did not stop") }
}
```

The test uses a unique name and cleans up only the ID it created, even if an assertion fails. No host mounts, published ports or privileged mode. The image must already exist from Phase 04.

```bash
go fmt ./...
go mod tidy
DOCKER_TEST_HOST=unix:///var/run/docker.sock go test -v ./internal/docker -run '^TestContainerLifecycle$' -count=1
docker ps -a --filter label=suppliertrust.purpose=sdk-demo
```

Verification: test passes and its container is gone. If cleanup fails, inspect the exact logged ID and remove only that demo resource after confirming ownership. Never use prune. Commit `feat: implement Docker container lifecycle`.

### Phase 06 — Implement network management

Purpose: Create an isolated bridge network for future blockchain containers.

Create `internal/docker/network.go`:

```go
package docker

import (
    "context"
    "github.com/moby/moby/api/types/network"
    "github.com/moby/moby/client"
)

func (m *Manager) CreateNetwork(ctx context.Context, name string, labels map[string]string) (string, error) {
    result, err := m.cli.NetworkCreate(ctx, name, client.NetworkCreateOptions{
        Driver: "bridge", Labels: labels,
    })
    return result.ID, err
}

func (m *Manager) InspectNetwork(ctx context.Context, id string) (network.Inspect, error) {
    result, err := m.cli.NetworkInspect(ctx, id, client.NetworkInspectOptions{})
    return result.Network, err
}

func (m *Manager) RemoveNetwork(ctx context.Context, id string) error {
    _, err := m.cli.NetworkRemove(ctx, id, client.NetworkRemoveOptions{})
    return err
}
```

Create `internal/docker/network_test.go`:

```go
package docker

import ("context"; "testing"; "time")

func TestNetworkLifecycle(t *testing.T) {
    m := testManager(t)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    name := demoName("network")
    id, err := m.CreateNetwork(ctx, name, map[string]string{"suppliertrust.purpose":"sdk-demo"})
    if err != nil { t.Fatal(err) }
    t.Log("created", name, id)
    t.Cleanup(func() {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()
        if err := m.RemoveNetwork(ctx, id); err != nil { t.Error(err) }
    })
    info, err := m.InspectNetwork(ctx, id)
    if err != nil { t.Fatal(err) }
    if info.Name != name || info.Driver != "bridge" { t.Fatal("unexpected network") }
}
```

A bridge network connects containers on one host. It is not a Fabric channel and is not a complete security boundary. Attaching actual Fabric nodes belongs to later features.

```bash
go fmt ./...
DOCKER_TEST_HOST=unix:///var/run/docker.sock go test -v ./internal/docker -run '^TestNetworkLifecycle$' -count=1
docker network ls --filter label=suppliertrust.purpose=sdk-demo
```

Verification: test passes; its network is removed. Commit `feat: implement Docker network operations`.

### Phase 07 — Implement volume management

Purpose: Learn persistent storage that can survive container replacement.

Create `internal/docker/volume.go`:

```go
package docker

import (
    "context"
    "github.com/moby/moby/api/types/volume"
    "github.com/moby/moby/client"
)

func (m *Manager) CreateVolume(ctx context.Context, name string, labels map[string]string) (string, error) {
    result, err := m.cli.VolumeCreate(ctx, client.VolumeCreateOptions{
        Name: name, Driver: "local", Labels: labels,
    })
    return result.Volume.Name, err
}

func (m *Manager) InspectVolume(ctx context.Context, name string) (volume.Volume, error) {
    result, err := m.cli.VolumeInspect(ctx, name, client.VolumeInspectOptions{})
    return result.Volume, err
}

func (m *Manager) RemoveVolume(ctx context.Context, name string) error {
    _, err := m.cli.VolumeRemove(ctx, name, client.VolumeRemoveOptions{})
    return err
}
```

Create `internal/docker/volume_test.go`:

```go
package docker

import ("context"; "testing"; "time")

func TestVolumeLifecycle(t *testing.T) {
    m := testManager(t)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    name := demoName("volume")
    labels := map[string]string{"suppliertrust.purpose": "sdk-demo", "suppliertrust.demo-id": name}
    created, err := m.CreateVolume(ctx, name, labels)
    if err != nil { t.Fatal(err) }
    t.Log("created", created)
    info, err := m.InspectVolume(ctx, created)
    if err != nil { t.Fatal(err) }
    if info.Name != name || info.Labels["suppliertrust.demo-id"] != name {
        t.Fatal("volume ownership mismatch; do not remove")
    }
    t.Cleanup(func() {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()
        if err := m.RemoveVolume(ctx, created); err != nil { t.Error(err) }
    })
    if info.Driver != "local" { t.Fatal("unexpected volume driver") }
}
```

Docker can return an existing named volume on create. The test checks ownership before registering deletion. Real ledger volumes must never be automatically deleted on container removal or engine shutdown. This phase verifies the volume lifecycle, not data persistence across container recreation; that will be verified when volumes are mounted in provisioning features.

```bash
go fmt ./...
DOCKER_TEST_HOST=unix:///var/run/docker.sock go test -v ./internal/docker -run '^TestVolumeLifecycle$' -count=1
docker volume ls --filter label=suppliertrust.purpose=sdk-demo
```

Verification: test passes; its empty demo volume is removed. Commit `feat: implement Docker volume operations`.

### Phase 08 — Integrate Docker readiness

Purpose: Let NestJS later distinguish a running Go process from an engine that can reach Docker.

Keep `GET /health` unchanged. Add authenticated `GET /ready`, returning 200 when Docker responds and 503 when unavailable. This is a connectivity check, not proof that Fabric is ready or that all Docker operations are authorized.

Append to root `.env.example` and configure the actual root `.env` without overwriting existing settings:

```dotenv
DOCKER_HOST=unix:///var/run/docker.sock
```

Use your actual local socket. In `internal/config/config.go`, add `DockerHost string` to `Config`. In `Load`, before returning, read `host := os.Getenv("DOCKER_HOST")`; if empty, set `host = "unix:///var/run/docker.sock"`. Include `DockerHost: host` in the returned struct. Preserve all existing token/port validation and actual environment loader. Note: the updated Feature 04 guide describes automatic root `.env` loading but its shown `Load()` only reads process variables. Verify your actual implementation; if it does not load the file, export the engine settings before launch (see below). Do not implement an ad-hoc dotenv parser or source an untrusted file.

In `cmd/server/main.go`, add import `"supplier-trust/engine/internal/docker"`. Immediately after successful `config.Load()`:

```go
manager, err := docker.New(cfg.DockerHost)
if err != nil { return err }
defer manager.Close()
```

Change the server handler to `api.NewRouter(cfg.Token, manager.Ping)`. Keep the existing listener, timeouts and graceful shutdown. One client is shared for the lifetime of the process. Do not require a successful ping at startup: the engine can report not-ready while Docker is unavailable.

In `internal/api/router.go`, add imports `context` and `time`. Change the signature to:

```go
func NewRouter(token string, checkDocker func(context.Context) error) http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, health.Check())
    })
    mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
        ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
        defer cancel()
        if err := checkDocker(ctx); err != nil {
            writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status":"not_ready"})
            return
        }
        writeJSON(w, http.StatusOK, map[string]string{"status":"ready"})
    })
    return security.RequireToken(token, mux)
}
```

Preserve existing imports for `net/http`, `health` and `security`. A function parameter is enough to test readiness without Docker; no interface hierarchy needed. Do not return raw Docker errors, socket paths or credentials to API callers.

Update existing `router_test.go` to import `context` and `errors` and replace `NewRouter("test-token")` with `NewRouter("test-token", func(context.Context) error { return nil })`. Keep existing health tests and add:

```go
func TestReady(t *testing.T) {
    for _, tc := range []struct { err error; token string; status int; body string }{
        {nil, "test-token", 200, "ready"},
        {errors.New("daemon unavailable"), "test-token", 503, "not_ready"},
        {nil, "", 401, ""},
    } {
        router := NewRouter("test-token", func(context.Context) error { return tc.err })
        req := httptest.NewRequest("GET", "/ready", nil)
        if tc.token != "" { req.Header.Set("Authorization", "Bearer "+tc.token) }
        rec := httptest.NewRecorder()
        router.ServeHTTP(rec, req)
        if rec.Code != tc.status { t.Fatalf("got %d, want %d", rec.Code, tc.status) }
        if tc.body != "" {
            var body struct { Status string `json:"status"` }
            if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != tc.body {
                t.Fatal("unexpected readiness response")
            }
        }
    }
}
```

Verification: `go fmt ./...`, `go test ./...`, `go build ./...`. Existing health/auth tests and new readiness tests must pass. Commit root `.env.example` and intentional engine changes with `feat: integrate Docker readiness check`.

### Phase 09 — Verify Docker integration

Purpose: Verify the complete foundation and leave no demonstration resources running.

From engine directory:

```bash
go fmt ./...
go mod tidy
go vet ./...
go test ./...
go build ./...
DOCKER_TEST_HOST=unix:///var/run/docker.sock go test -v ./internal/docker -count=1
```

All opt-in tests must pass, not skip. Use the verified socket. The image test was already run in Phase 04; if the image is absent, rerun that phase's test before the full suite. From repository root, if your existing environment loader is not available, use the following only with a trusted shell-compatible `.env` (otherwise export the required engine variables securely by your existing method):

```bash
( set -a; . ./.env; set +a; cd blockchain/engine; go run ./cmd/server )
```

From root in another terminal, using the same trusted environment:

```bash
curl -i http://127.0.0.1:8081/ready
( set -a; . ./.env; set +a; printf 'header = "Authorization: Bearer %s"\n' "$ENGINE_API_TOKEN" | curl --config - -i http://127.0.0.1:8081/ready )
( set -a; . ./.env; set +a; printf 'header = "Authorization: Bearer %s"\n' "$ENGINE_API_TOKEN" | curl --config - -i http://127.0.0.1:8081/health )
```

Expected: 401, 200 with `{"status":"ready"}`, and 200 with `{"status":"ok"}`. Adjust port if configured differently. To verify unavailable Docker without stopping your daemon, stop only the Go server and restart it with an explicitly exported `DOCKER_HOST=unix:///nonexistent-suppliertrust-demo.sock` (ensure that path does not exist and the environment loader preserves exported values). Authenticated `/ready` should return 503 and `/health` 200. Stop the server and restore normal settings. Do not change socket permissions or stop other services.

```bash
docker ps -a --filter label=suppliertrust.purpose=sdk-demo
docker network ls --filter label=suppliertrust.purpose=sdk-demo
docker volume ls --filter label=suppliertrust.purpose=sdk-demo
git status --short
git ls-files .env
```

Review only resources from this exercise; if leftovers exist, inspect ownership and clean up exact IDs/names. No broad prune or forced deletion. The cached demo image may remain. `.env` must not be tracked. Review and commit intentional fixes with `test: verify Docker integration`; commit the guide with `docs: add Docker integration guide`.

## 5. Final engine structure

```text
blockchain/engine/
├── cmd/server/main.go
├── internal/
│   ├── api/                  # Existing router, response and tests
│   ├── config/               # Existing configuration and tests
│   ├── docker/
│   │   ├── client.go
│   │   ├── client_test.go
│   │   ├── image.go
│   │   ├── image_test.go
│   │   ├── container.go
│   │   ├── container_test.go
│   │   ├── network.go
│   │   ├── network_test.go
│   │   ├── volume.go
│   │   └── volume_test.go
│   ├── health/               # Existing process health
│   └── security/             # Existing bearer authentication
├── go.mod
└── go.sum
```

All Docker files belong to one package. Tests live alongside the code. No new service layers or future empty packages. The manager is an internal low-level adapter, not yet a provisioning service. Later features must add ownership checks, idempotency, validated resource specifications and reconciliation before exposing provisioning operations.

## 6. Completion criteria

- Compatible SDK version pinned and dependency files committed.
- Docker client connects through the verified local socket.
- Image, container, network and volume tests pass against Docker; demonstration resources cleaned up.
- Existing authenticated `/health` remains unchanged; authenticated `/ready` reports Docker connectivity with 200/503; unauthenticated requests return 401.
- Build, vet and unit tests pass; no secrets tracked; existing NestJS, TypeORM, Yarn, Swagger and logical CQRS architecture untouched.
- Update `wiki/CHAT_CONTEXT.md` with actual SDK/Go versions, any implementation deviations and verified progress after completion.

## 7. Next feature

Feature 06 — Frontend Setup (`06_FRONTEND_SETUP.md`). Do not begin until Feature 05 is verified and confirmed. Actual Fabric provisioning starts in later features according to the implementation plan.

## 8. References

- [Docker SDK examples](https://docs.docker.com/reference/api/engine/sdk/examples/)
- [Moby SDK module guidance](https://github.com/moby/moby#go-modules)
- [Pinned Go client API](https://pkg.go.dev/github.com/moby/moby/client@v0.6.3)
- [Docker Engine security](https://docs.docker.com/engine/security/)

Guide status: proposed implementation based on the updated Feature 04 document and SDK API reference. Code has not been compiled against the SDK or executed against a Docker daemon in this session. Phase verification is mandatory.
