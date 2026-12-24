# Change Log

## [v0.1.1] - 24.12.2026
### Added
* Local self-contained `errorFormatterService` implementation (`errFmt`, `codedError`, `defaultErrorsFmtSvc`) — no external formatter library dependency
### Changed
* `NewHTTPHealthChecker`, `NewProbeStatesUnit`, `newHTPProbeCheckerServer`, `newHTTPHandler`, `newRecoveryMiddleware`, `newMiddleware` now fall back to the package-level default error formatter (`defaultErrorsFmtSvc`) when a nil formatter is passed; a non-nil formatter keeps priority

## [v0.1.0] - 24.12.2026
### Removed
* `probe_state_list`, `probe_state_unit`, `unified_value`, `probe_unit_result`, `probe_status` and their public types
* easyjson dependency (`github.com/mailru/easyjson`, `github.com/josharian/intern`)
### Added
* `NewProbeStatesUnit(errFmtSvc)` — probe states registry over named `*states.StatesPool` buckets
* `RegisterStatesPool(name, pool)` — bucket registration with validation (empty name, nil pool, duplicate name)
* `probeUnit.AddStatesUnit(statesSvc)` — extra states unit registration on a probe
* Dependencies: `bc-wallet-common-lib-states` v0.1.3, `bc-wallet-common-lib-unifields` v0.2.2
### Changed
* **Breaking:** public API — probe state mutation methods replaced by `StatesPool` buckets; callbacks are configured by the pool owner via `pool.RegisterCallback`
* **Breaking:** JSON report — `data` is now an object keyed by bucket name (was a list)
* **Breaking:** HTTP status code — 500 on `FAILED` (was 418)
* A probe aggregates multiple states units; bucket name collisions resolve last-write-wins
* `Add*Probe*` methods accept variadic `statesSvc ...probeStatesService`

## [v0.0.11] - 02.10.2026
### Added
* `UnifiedValue` internal type — typed container for base values (string, int/int8–int64, uint/uint8–uint64, float32/float64, error, time.Time) with zap-style per-subtype variants
* `ProbeStatesUnit.SetStateValue(name string, value any) error` — set arbitrary typed state values without depending on healthcheck internals
* `MapTo(v any) error` on `unifiedValue` — extract stored value into caller's variable via reflection using `AssignableTo` for interfaces and complex types
### Changed
* `ProbeUnitResult` now uses single `Value *unifiedValue` field instead of separate `Message string` and `Code uint16` — breaking JSON change
* Replaced `easyjson.MarshalToWriter` with standard `encoding/json.NewEncoder` for HTTP responses

## [v0.0.10] - 29.09.2026
### Added
* 5 separate monitoring checks (startup, readiness, liveness, general health, ping) — each runs independently with its own settings
* Concurrent status reporting — multiple services can update probe results simultaneously without conflicts
### Changed
* Better error handling — internal failures return proper server errors instead of crashing the service

## [v0.0.8, v0.0.9] - 15.03.2025
### Changed
* Added support of Go 1.23
* Updated License
  * Copyright - new year 2025
  * Added License banner to *.go files
* Added support of last version of lib-errors/lib-tinyerrors
* Added linter and fixed up all linter issues
* Added support of last common-lib-* versions:
  * bc-wallet-common-lib-errors v0.0.10
  * bc-wallet-common-lib-logger v0.0.12

## [v0.0.7] - 03.10.2024
### Added
* Added linters checks:
  * Added linters config
  * Fixed all liners issues
* Changed error formatter interface - need for new version of lib-errors

## [v0.0.5, v0.0.6] - 28.09.2024
### Added
* Added support of new version of lib-logger library
* Added support of new ver of lib-errors library
* Added slog.Logger
### Changed
* Removed zap.Logger dependency
* Changed MIT License to NON-AI MIT
* Added License banner to all *.go files

## [v0.0.4] - 16.04.2024
### Changed
* Bump golang version 1.19 -> 1.22

## [v0.0.3] - 13.04.2024
### Changed
* Refactored healthcheck service:
  * Probe http-server now is internal package entity
  * Changed probe unit dependency requirements
  * Added new field to probe config structs
  * Changed shutdown flow

## [v0.0.2] - 09.02.2023 10:38 MSK
### Added
* Separated config by probe type. Added readme.md file
### Changed
* Refactored healthcheck service - moved to new repository - https://github.com/crypto-bundle/bc-wallet-common-lib-healthcheck
* Switched-back to MIT license