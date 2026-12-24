// MIT NON-AI License
//
// Copyright (c) 2022-2026 Aleksei Kotelnikov(gudron2s@gmail.com)
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of the software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions.
//
// The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
//
// In addition, the following restrictions apply:
//
// 1. The Software and any modifications made to it may not be used for the purpose of training or improving machine learning algorithms,
// including but not limited to artificial intelligence, natural language processing, or data mining. This condition applies to any derivatives,
// modifications, or updates based on the Software code. Any usage of the Software in an AI-training dataset is considered a breach of this License.
//
// 2. The Software may not be included in any dataset used for training or improving machine learning algorithms,
// including but not limited to artificial intelligence, natural language processing, or data mining.
//
// 3. Any person or organization found to be in violation of these restrictions will be subject to legal action and may be held liable
// for any damages resulting from such use.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
// DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
// OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

// Package healthcheck provides Kubernetes-style HTTP probes for application lifecycle monitoring.
//
// It manages five independent checks — each runs on its own HTTP server with configurable port,
// path, timeouts, listen address, and enable/disable flag:
//
//   - Startup    (:8202 /startup)  — verifies application has finished initializing
//   - Readiness  (:8201 /readiness) — determines whether the service can accept traffic
//   - Liveness   (:8200 /liveness) — detects if the process is frozen or stuck
//   - Health     (:8080 /health)   — aggregates the overall health of all internal components
//   - Ping       (:8202 /ping)     — lightweight connectivity check (returns pong)
//
// Each probe can be enabled or disabled independently through environment variables.
package healthcheck // import "github.com/crypto-bundle/bc-wallet-common-lib-healthcheck/pkg/healthcheck"

// # Design Principle
//
// The healthcheck system is organized into three isolated layers, each owning a distinct responsibility:
//
//   - **HTTPCheckerAPI** — read-only HTTP layer. Handles incoming requests for all five probes and never
//     writes state. Every request polls all states units registered on the probe (in registration order),
//     merges their bucket reports into one response and returns an HTTP 200 or 500. Public methods are defined
//     on the type returned by [NewHTTPHealthChecker]: AddLivenessProbeChecker, AddRedinessProbeUnit,
//     AddStartupProbeUnit, ListenAndServe.
//   - **ProbeStatesService** — state registry only. A probe keeps a registry of named buckets, where each
//     bucket is a *states.StatesPool from the bc-wallet-common-lib-states library. A single probe can
//     aggregate several independent registries. It provides two operations:
//       - Registration ← called once by BusinessLogicService: RegisterStatesPool
//       - Reads → called by HTTPCheckerAPI: GetStatus
//     It does not know about HTTP, serves no requests, and understands no business logic.
//   - **BusinessLogicService** — any component that monitors internal dependencies
//     (MonitorServiceComponent, heartbeat handlers) implements this role. It owns the StatesPool instances,
//     pushes state values into them and registers them in a probe states unit through RegisterStatesPool.
//     The units are attached to a probe either via the variadic statesSvc parameter of the Add*Probe*
//     methods or via the probeUnit.AddStatesUnit method; both keep the units polled in registration order.
//     Bucket name collisions across units are resolved last-write-wins. Callback closures are configured by
//     the pool owner on the pool itself via the public pool.RegisterCallback method before registration —
//     the probe only reads top-of-stack values.
//     The healthcheck layer has no knowledge of which specific services exist — it only interacts through
//     the interfaces documented above.
//
// ```
// ┌─────────────┐  read   ┌───────────────────┐  read   ┌─────────────────────────┐  register  ┌─────────────────────┐
// │  HTTPClient │────────▶│   HTTPProbeServer │────────▶│    ProbeStatesService   │◀───────────│ BusinessLogicService│
// │             │         │                   │         │                         │            │                     │
// │ ◄───────────┘         └───────────────────┘         │ GetStatus / Register    │            │ StatesPool.Push +   │
// │ HTTP Response     (handles /liveness,               └─────────────────────────╯            │ callback closure    |
// │ 200 / 500   |       /readiness, ... endpoints)                                              └─────────────────────╯
// └─────────────┘
//
// ```
//
// Data flows unidirectionally left-to-right for requests (HTTPClient → HTTPProbeServer → ProbeStatesService),
// and right-to-left for registration (BusinessLogicService → ProbeStatesService). Every probe response leaves
// back to the HTTPClient via the same endpoint the request entered on.
//
// This separation keeps the healthcheck library decoupled from business logic.
// Probes report only the state recorded by whatever monitor owns that component.
//
// # Getting Started
//
// Create states pools, configure callbacks on them, register the pools in a probe
// unit and wire probes into a checker:
//
//	dbPool, _ := states.NewStatesPool()
//	dbPool.RegisterCallback("db", func(field unifields.Unifielder) error {
//	    // called on every push into the "db" stack; return an error to abort the push
//	    return nil
//	})
//
//	probeUnit := healthcheck.NewProbeStatesUnit(errSvc)
//	_ = probeUnit.RegisterStatesPool("db", dbPool)
//
//	checker := healthcheck.NewHTTPHealthChecker(errSvc, log, cfg)
//	_ = checker.AddLivenessProbeChecker(livenessCfg, probeUnit)
//	_ = checker.AddRedinessProbeUnit(readinessCfg, probeUnit, anotherUnit) // variadic: several units per probe
//	_ = checker.AddStartupProbeUnit(startupCfg)                             // no units: empty probe
//	go checker.ListenAndServe(ctx)
//
// Business components push state values into their own pools:
//
//	_ = dbPool.Push("db", gen.String("connected"))       // bucket reports OK
//	_ = dbPool.Push("db", gen.Err(dbErr))                // bucket reports FAILED
//
// When a probe responds, the caller receives [probeStatusReport]. The data field is an object
// keyed by bucket name; a probe without any registered unit reports an empty data object:
//
//	{
//	  "status": "OK",
//	  "probe_name": "liveness_checker_unit",
//	  "data": {
//	    "db": {
//	      "name": "db",
//	      "status": "OK",
//	      "values": {
//	        "db": { "field_name": "db", "field_value": "connected", "status": "OK" }
//	      }
//	    }
//	  }
//	}
//
// # Configuration
//
// Per-probe settings use `envconfig` struct tags for injection from environment variables.
// Use [ProbesConfig] to manage all five configs together, or attach individual config structs
// ([LivenessHTTPConfig], [ReadinessHTTPConfig], etc.) when configuring a single probe.
//
// Default values:
//
//	Liveness  : port 8200, path /liveness
//	Readiness : port 8201, path /readiness
//	Startup   : port 8202, path /startup
//	Health    : port 8080, path /health
//	Ping      : port 8202, path /ping
//
// Each probe supports configurable read/write timeouts (defaults 5s read, 10s write).
//
// # State Buckets
//
// A probe unit maintains a registry of named buckets. Each bucket is registered with
// [probeStatesUnit.RegisterStatesPool]; the probe only reads the top-of-stack values and never
// mutates the pools. Callback closures are configured by the pool owner on the pool itself via
// the public pool.RegisterCallback method, before the pool is handed to the probe. Multiple
// buckets — including several buckets over the same pool — are registered by repeated calls
// with different names.
//
// [probeStatesUnit.GetStatus] snapshots the registry. For every bucket it reads the top value of
// the stack with the bucket name:
//
//   - no push yet, or the stack is unknown → the bucket is FAILED with an empty field_value;
//   - the top value marshals to string → the bucket is OK with that string as field_value;
//   - the top value marshals to error (a gen.Err field pushed by the caller) → the bucket is
//     FAILED with the error text as field_value;
//   - any other value violates the string-or-error contract → the bucket is FAILED with an
//     empty field_value.
//
// A bucket always contributes exactly one record in its values map, keyed by the bucket name:
// the pool has no API to enumerate stacks and unifields.Unifielder values are unnamed. The bucket
// status equals the status of that single record. The overall probe status is FAILED when at
// least one bucket of any registered unit is FAILED; a probe without registered units, and an
// empty registry, both report OK with an empty data object.
//
// # Response Semantics
//
// All five probes return identical JSON structure; only the HTTP status differs:
//
//   - HTTP 200 OK — the probe status is "OK", all registered buckets are healthy (or no units are registered)
//   - HTTP 500 — any registered bucket reports failure
//
// # Middleware & Recovery
//
// Every probe runs with a panic-recovery middleware. Unhandled panics produce an HTTP 500
// response with diagnostic details logged via slog (tags: recovery_error, recovery_time).
//
// # Errors
//
// Registration returns:
//
//   - [ErrProbeTypeNotEnabled] — the probe is disabled in configuration
//   - [ErrProbeAlreadySettled] — a probe for this index is already registered
//   - [ErrProbeStatesUnitNil] — a nil probe states unit was passed to a probe
//   - [ErrProbeStateBucketNameEmpty] — the bucket name is empty
//   - [ErrProbeStateBucketPoolNil] — the bucket pool is nil
//   - [ErrProbeStateBucketDuplicate] — a bucket with the same name is already registered
//
// # Exported Types
//
// | Type                    | Role                                                        |
// |-------------------------|-------------------------------------------------------------|
// | [ProbesConfig]          | Aggregator of all five probe configs, nil-safe              |
// | [LivenessHTTPConfig]    | Liveness-specific settings (port, path, timeouts)           |
// | [ReadinessHTTPConfig]   | Readiness-specific settings                                 |
// | [StartupHTTPConfig]     | Startup-specific settings                                   |
// | [HealthcheckHTTPConfig] | General health endpoint settings                            |
// | [PingProbeHTTPConfig]   | Ping/pong connectivity check settings                       |
// | [NewHTTPHealthChecker]  | Constructs the coordinator that manages probe servers       |
// | [NewProbeStatesUnit]    | Creates a probe states registry over StatesPool buckets     |
//
// Units are attached to a probe through the variadic statesSvc parameter of the Add*Probe*
// methods or through the probeUnit.AddStatesUnit method. A probe may carry no units at all —
// such a probe responds with an empty data object, status OK and HTTP 200.
