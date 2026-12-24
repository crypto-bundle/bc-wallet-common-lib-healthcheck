# bc-wallet-common-lib-healthcheck

## Description

Go library for managing Kubernetes-style HTTP healthcheck probes. Provides **five independent probes** — each runs on its own HTTP server with configurable port, path, timeouts, listen address, and enable/disable flag:

| Probe       | Default Port | Default Path | Purpose |
|-------------|-------------|--------------|---------|
| Startup     | 8202        | `/startup`   | Verifies the application has finished initializing before accepting traffic |
| Readiness   | 8201        | `/readiness` | Determines whether the service can accept traffic (used by load balancers) |
| Liveness    | 8200        | `/liveness`  | Detects if the process is frozen or stuck; signals Kubernetes to restart |
| Health      | 8080        | `/health`    | Aggregates the overall health of all registered internal components |
| Ping        | 8202        | `/ping`      | Lightweight connectivity check (returns `pong`) |

Each probe can be enabled or disabled independently through environment variables.

---

## Architecture

### Three-layer separation

The healthcheck system follows a strict architectural boundary: each layer owns a single responsibility and interacts with adjacent layers through well-defined interfaces.

### HTTPCheckerAPI — Read-only HTTP Layer

Serves incoming HTTP requests for all five probe endpoints. Never writes state — every request reads the latest snapshot from the probe states registry and returns HTTP 200 or 500. Public methods are defined on the type returned by `NewHTTPHealthChecker`:

| Method | Description |
|---|---|
| `AddLivenessProbeChecker(cfg, statesSvc...)` | Register liveness probe (auto-enabled when `PROBE_LIVENESS_ENABLED=true`) |
| `AddRedinessProbeUnit(cfg, statesSvc...)` | Register readiness probe handler |
| `AddStartupProbeUnit(cfg, statesSvc...)` | Register startup probe handler |
| `ListenAndServe(ctx)` | Launches all registered probe servers as goroutines; blocks until ctx is cancelled |

Each registration receives a config implementing `probeCheckerConfigService` and one or more state
registries implementing `probeStatesService`. The variadic `statesSvc` parameter may be omitted
entirely — a probe without units responds with an empty `data` object, status `OK` and HTTP 200.
Units are polled in registration order; bucket name collisions across units are resolved
last-write-wins. Units can also be attached later through `probeUnit.AddStatesUnit`.

### ProbeStatesService — State Bucket Registry

The probe unit (`NewProbeStatesUnit`) keeps a registry of **named buckets**, where each bucket is a `*states.StatesPool` from the [bc-wallet-common-lib-states](https://github.com/crypto-bundle/bc-wallet-common-lib-states) library. Two categories of operations:

| Category | Methods | Direction |
|---|---|---|
| Registration | `RegisterStatesPool(name, pool)` | ← called once by BusinessLogicService |
| Reads | `GetStatus()` | → called by HTTPCheckerAPI |

A single probe can aggregate several independent registries; each registered unit contributes
its buckets to the probe response.

It does not know about HTTP. It neither serves requests nor understands business logic. Registration only validates the input and records the (name, pool) pair — the probe never mutates the pools and only reads top-of-stack values.

### BusinessLogicService — External State Manager

Any component that monitors internal dependencies (e.g., `MonitorServiceComponent`, heartbeat handlers) implements this role. It owns the `StatesPool` instances, pushes state values into them (`gen.String(...)`, `gen.Err(...)` from [bc-wallet-common-lib-unifields](https://github.com/crypto-bundle/bc-wallet-common-lib-unifields)) and registers them in the probe via `RegisterStatesPool`. **Callback closures** are configured by the pool owner on the pool itself through the public `pool.RegisterCallback(name, clb)` method, before the pool is handed to the probe. The healthcheck layer has no knowledge of which specific services exist — it only interacts through the interfaces documented in HTTPCheckerAPI and ProbeStatesService.

![Architecture](./doc/architecture.svg)

[View PUML source](./doc/architecture.puml)

Data flows unidirectionally left-to-right for requests (**HTTPClient → HTTPProbeServer → ProbeStatesService**),
and right-to-left for registration (**BusinessLogicService → ProbeStatesService**). Every probe response leaves
back to the **HTTPClient** via the same endpoint the request entered on.

This separation keeps the healthcheck library decoupled from business logic. Probes report only the state recorded by whatever monitor owns that component.

---

## Exported Components

### ProbesConfig — Unified Config Aggregator

Aggregates all five probe configurations into a single struct. All sub-configs are nil-safe — accessing a missing sub-config returns safe defaults.

```go
&ProbesConfig{
    LivenessProbeHTTPSrv:   &LivenessHTTPConfig{},
    RedinessProbeHTTPSrv:   &ReadinessHTTPConfig{},
    StartupProbeHTTPSrv:    &StartupHTTPConfig{},
    HealthcheckHTTPSrv:     &HealthcheckHTTPConfig{},
    PingHTTPSrv:            &PingProbeHTTPConfig{},
}
```

Populate the fields directly or process `envconfig` tags from environment variables.

**Methods:**
- `IsLivenessProbeEnable() bool` / `GetLivenessListenAddress() string`
- `IsReadinessProbeEnable() bool` / `GetReadinessListenAddress() string`
- `IsStartupProbeEnable() bool` / `GetStartupListenAddress() string`
- `IsHealthcheckProbeEnable() bool` / `GetHealthcheckListenAddress() string`
- `IsPongProbeEnable() bool` / `GetPingListenAddress() string`
- Per-probe getters: `Get{Probe}ProbeRequestPath()`, `Get{Probe}ProbeReadTimeout()`, `Get{Probe}ProbeWriteTimeout()`, `Get{Probe}ProbeListenPort()`

### HTTP Config Structs — Per-Probe Settings

| Type              | Description                          |
|-------------------|--------------------------------------|
| `LivenessHTTPConfig`   | Liveness probe settings (port, path, timeouts, enabled flag) |
| `ReadinessHTTPConfig`  | Readiness probe settings             |
| `StartupHTTPConfig`    | Startup probe settings               |
| `HealthcheckHTTPConfig`| General health endpoint settings     |
| `PingProbeHTTPConfig`  | Ping/pong connectivity check settings|

Each struct exposes `Is{Probe}ProbeEnable()` and typed getters for port, path, read/write timeouts, and listen address. They implement the `probeCheckerConfigService` interface methods (`GetListenAddress()`, `GetHTTPReadTimeout()`, `GetHTTPWriteTimeout()`, `GetRequestURL()`, `GetProbeName()`).

### NewHTTPHealthChecker — Coordinator Factory

Constructs the healthcheck coordinator that manages all probe HTTP servers. Returns a pointer to the internal checker type whose public methods control probe lifecycle.

```go
func NewHTTPHealthChecker(
    errFmtSvc errorFormatterService,
    log *log.Logger,
    cfgSvc configService,
) *httpHealthChecker
```

### httpHealthChecker — Probe Lifecycle Methods

Public receiver methods on the checker returned by `NewHTTPHealthChecker`:

| Method                              | Description |
|-------------------------------------|-------------|
| `AddLivenessProbeChecker(cfg, statesSvc...)` | Register liveness probe handler (auto-enabled when `PROBE_LIVENESS_ENABLED=true`) |
| `AddRedinessProbeUnit(cfg, statesSvc...)`    | Register readiness probe handler |
| `AddStartupProbeUnit(cfg, statesSvc...)`     | Register startup probe handler |
| `ListenAndServe(ctx context.Context) error` | Launches all registered probe servers as goroutines; blocks until ctx is cancelled |

Parameters:
- `cfg` — implements `probeCheckerConfigService` (provides listen addr, timeouts, request URL, probe name)
- `statesSvc` — variadic; each value implements `probeStatesService` (registry of StatesPool buckets).
  Omitting the parameter creates a probe without units — it responds with an empty `data` object

### NewProbeStatesUnit — Probe States Registry

```go
func NewProbeStatesUnit(errFmtSvc errorFormatterService) *probeStatesUnit
```

Creates an empty registry of named StatesPool buckets, safe for concurrent use.

**Methods:**
- `RegisterStatesPool(name string, pool *states.StatesPool) error` — validates the input and records the (name, pool) pair. Register multiple buckets by repeated calls with different names. Returns an error for an empty name, a nil pool, or a duplicate name. Callback closures are not accepted here — the pool owner configures them on the pool itself (`pool.RegisterCallback(name, clb)`) before registration; the probe only reads top-of-stack values.
- `GetStatus() *probeStatusReport` — builds a snapshot report over the registered buckets (see *State Buckets* below).

### probeStatusReport — Aggregated Status Response

Top-level JSON response body returned by all five probes:

```go
type probeStatusReport struct {
    Status    string                       `json:"status"`     // "OK" or "FAILED"
    ProbeName string                       `json:"probe_name"` // filled from probe config
    Data      map[string]probeBucketReport `json:"data"`       // keyed by bucket name
}

type probeBucketReport struct {
    Name   string                      `json:"name"`
    Status string                      `json:"status"`
    Values map[string]probeValueReport `json:"values"`
}

type probeValueReport struct {
    FieldName  string `json:"field_name"`
    FieldValue string `json:"field_value"`
    Status     string `json:"status"`
}
```

### State Buckets

`GetStatus` snapshots every registered bucket by reading the top value of the stack named after the bucket (`pool.GetTop(name)`):

| Top value | Bucket status | `field_value` |
|---|---|---|
| no push yet (known but empty stack) or unknown stack | `FAILED` | `""` |
| marshals to string (`gen.String`) | `OK` | the string |
| marshals to error (`gen.Err`) | `FAILED` | `err.Error()` |
| anything else (contract violation) | `FAILED` | `""` |

A bucket always contributes exactly one record in its `values` map, keyed by the bucket name — the pool has no stack-listing API and `unifields.Unifielder` values are unnamed. The bucket status equals the status of that record. The overall probe status is `FAILED` when at least one bucket of any registered unit is `FAILED`; an empty registry — and a probe without registered units — reports `OK` with an empty `data` object (`{}`).

---

## Getting Started

```go
import (
    "context"
    "log"
    "time"

    hc "github.com/crypto-bundle/bc-wallet-common-lib-healthcheck/pkg/healthcheck"
    states "github.com/crypto-bundle/bc-wallet-common-lib-states/pkg/states"
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

// 1. Create config (fill fields directly or process envconfig tags)
cfg := &hc.ProbesConfig{
    LivenessProbeHTTPSrv: &hc.LivenessHTTPConfig{HealthCheckLivenessEnabled: true},
    RedinessProbeHTTPSrv: &hc.ReadinessHTTPConfig{HealthCheckReadinessEnabled: true},
    StartupProbeHTTPSrv:  &hc.StartupHTTPConfig{HealthCheckStartupEnabled: true},
}

// 2. Create states pools (one per monitored component) and configure callbacks on them
dbPool, _ := states.NewStatesPool()

dbPool.RegisterCallback("db", func(field unifields.Unifielder) error {
    // invoked on every push into the "db" stack; return an error to abort the push
    return nil
})

// 3. Create probe states registry and register the pools as buckets
probeUnit := hc.NewProbeStatesUnit(errSvc)

_ = probeUnit.RegisterStatesPool("db", dbPool)

// 4. Build coordinator and register probes
checker := hc.NewHTTPHealthChecker(errSvc, log.Default(), cfg)

checker.AddLivenessProbeChecker(cfg.LivenessProbeHTTPSrv, probeUnit)       // one unit
checker.AddRedinessProbeUnit(cfg.RedinessProbeHTTPSrv, probeUnit, appUnit) // several units, variadic
checker.AddStartupProbeUnit(cfg.StartupProbeHTTPSrv)                       // no units: empty probe

// 5. Start servers (non-blocking)
ctx := context.Background()
go func() {
    if err := checker.ListenAndServe(ctx); err != nil {
        log.Printf("healthcheck stopped: %v", err)
    }
}()

// 6. Push state from your service components
_ = dbPool.Push("db", gen.String("connected"))
// or on failure
_ = dbPool.Push("db", gen.Err(someErr))
```

A full runnable demo lives in [examples/healthcheck/api](./examples/healthcheck/api).

---

## Configuration

Per-probe settings use `envconfig` struct tags for injection from environment variables.

| Variable                    | Default   | Description                       |
|-----------------------------|-----------|-----------------------------------|
| `PROBE_LIVENESS_ENABLED`         | `true`   | Enable/disable liveness probe           |
| `PROBE_LIVENESS_HTTP_PORT`       | `8200`   | Listen port                             |
| `PROBE_LIVENESS_HTTP_PATH`       | `/liveness` | HTTP endpoint path                  |
| `PROBE_LIVENESS_HTTP_READ_TIMEOUT`  | `5s`  | HTTP read timeout                     |
| `PROBE_LIVENESS_HTTP_WRITE_TIMEOUT` | `10s` | HTTP write timeout                    |
| `PROBE_READINESS_ENABLED`        | `true` | Enable/disable readiness probe          |
| `PROBE_READINESS_HTTP_PORT`      | `8201` | Listen port                             |
| `PROBE_READINESS_HTTP_PATH`      | `/readiness` | HTTP endpoint path                |
| `PROBE_READINESS_HTTP_READ_TIMEOUT`  | `5s` | HTTP read timeout                       |
| `PROBE_READINESS_HTTP_WRITE_TIMEOUT` | `10s` | HTTP write timeout                      |
| `PROBE_STARTUP_ENABLED`          | `true` | Enable/disable startup probe            |
| `PROBE_STARTUP_HTTP_PORT`        | `8202` | Listen port                             |
| `PROBE_STARTUP_HTTP_PATH`        | `/startup` | HTTP endpoint path                  |
| `PROBE_STARTUP_HTTP_READ_TIMEOUT`  | `5s` | HTTP read timeout                       |
| `PROBE_STARTUP_HTTP_WRITE_TIMEOUT` | `10s` | HTTP write timeout                      |
| `PROBE_HEALTHCHECK_ENABLED`      | `true` | Enable/disable health endpoint          |
| `PROBE_HEALTHCHECK_PORT`         | `8080` | Listen port                             |
| `PROBE_HEALTHCHECK_PATH`         | `/health` | HTTP endpoint path                   |
| `PROBE_HEALTHCHECK_READ_TIMEOUT`  | `5s` | HTTP read timeout                       |
| `PROBE_HEALTHCHECK_WRITE_TIMEOUT` | `10s` | HTTP write timeout                      |
| `PROBE_PING_ENABLED`             | `true` | Enable/disable ping endpoint            |
| `PROBE_PING_HTTP_PORT`           | `8202` | Listen port                             |
| `PROBE_PING_HTTP_PATH`           | `/ping` | HTTP endpoint path                      |
| `PROBE_PING_HTTP_READ_TIMEOUT`    | `5s` | HTTP read timeout                       |
| `PROBE_PING_HTTP_WRITE_TIMEOUT`   | `10s` | HTTP write timeout                      |

---

## Response Semantics

All five probes return the same JSON structure; only the HTTP status differs:

| Status | Meaning |
|--------|---------|
| `200 OK` | Probe status is `OK` — all registered buckets are healthy (or no units are registered) |
| `500` | Any registered bucket reports failure |

Example response (`data` is an object keyed by bucket name):
```json
{
  "status": "OK",
  "probe_name": "liveness_checker_unit",
  "data": {
    "db": {
      "name": "db",
      "status": "OK",
      "values": {
        "db": { "field_name": "db", "field_value": "connected", "status": "OK" }
      }
    },
    "cache": {
      "name": "cache",
      "status": "FAILED",
      "values": {
        "cache": { "field_name": "cache", "field_value": "connection refused", "status": "FAILED" }
      }
    }
  }
}
```

---

## Errors

Registration functions return structured errors:
- `ErrProbeTypeNotEnabled` — the probe is disabled in configuration
- `ErrProbeAlreadySettled` — a probe for this index is already registered
- `ErrProbeStatesUnitNil` — a nil probe states unit was passed to a probe
- `ErrProbeStateBucketNameEmpty` — the bucket name is empty
- `ErrProbeStateBucketPoolNil` — the bucket states pool is nil
- `ErrProbeStateBucketDuplicate` — a bucket with the same name is already registered

---

## Testing

Run tests locally:
```bash
make test
```

Run tests inside Docker:
```bash
make test-docker
```

---

## Contributors

* Author and maintainer — [@gudron (Alex V Kotelnikov)](https://github.com/gudron)

## Licence

**bc-wallet-common-lib-healthcheck** is licensed under the [MIT NON-AI](./LICENSE) License. Key restrictions:

1. The Software may not be used to train or improve machine learning algorithms (including NLP, data mining, AI)
2. The Software may not be included in any ML training dataset
3. Violations are subject to legal action
