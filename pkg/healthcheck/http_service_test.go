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

package healthcheck

import (
	"errors"
	"io"
	"log"
	"testing"
)

func newTestProbesConfig() *ProbesConfig {
	return &ProbesConfig{
		LivenessProbeHTTPSrv: &LivenessHTTPConfig{
			HealthCheckLivenessHTTPPath: "/liveness",
			HealthCheckLivenessEnabled:  true,
		},
		RedinessProbeHTTPSrv: &ReadinessHTTPConfig{
			HealthCheckReadinessHTTPPath: "/readiness",
			HealthCheckReadinessEnabled:  true,
		},
		StartupProbeHTTPSrv: &StartupHTTPConfig{
			HealthCheckStartupHTTPPath: "/startup",
			HealthCheckStartupEnabled:  true,
		},
	}
}

func TestProbeUnit_AddStatesUnit(t *testing.T) {
	cfg := &unitConfig{HTTPPath: "/probe", ProbeName: testProbeName}
	logger := log.New(io.Discard, "", 0)

	t.Run("rejects nil states unit", func(t *testing.T) {
		probe := newHTPProbeCheckerServer(newStubErrFmt(), logger, cfg)

		err := probe.AddStatesUnit(nil)
		if !errors.Is(err, ErrProbeStatesUnitNil) {
			t.Fatalf("expected ErrProbeStatesUnitNil, got %v", err)
		}
	})

	t.Run("registers units sequentially keeping registration order", func(t *testing.T) {
		probe := newHTPProbeCheckerServer(newStubErrFmt(), logger, cfg)

		firstUnit := NewProbeStatesUnit(newStubErrFmt())
		secondUnit := NewProbeStatesUnit(newStubErrFmt())

		err := probe.AddStatesUnit(firstUnit)
		if err != nil {
			t.Fatalf("add first states unit: %v", err)
		}

		err = probe.AddStatesUnit(secondUnit)
		if err != nil {
			t.Fatalf("add second states unit: %v", err)
		}

		const wantUnits = 2

		if len(probe.probeHandler.workers) != wantUnits {
			t.Fatalf("expected %d registered units, got %d", wantUnits, len(probe.probeHandler.workers))
		}

		if probe.probeHandler.workers[0] != firstUnit || probe.probeHandler.workers[1] != secondUnit {
			t.Fatalf("expected registration order [first, second], got %v", probe.probeHandler.workers)
		}
	})
}

func TestHTTPHealthChecker_AddProbeUnits(t *testing.T) {
	type addProbeFn func(
		checker *httpHealthChecker,
		cfg *ProbesConfig,
		units ...probeStatesService,
	) error

	tests := []struct {
		name     string
		probeIdx ProbeIndex
		disable  func(cfg *ProbesConfig)
		add      addProbeFn
	}{
		{
			name:     "liveness probe",
			probeIdx: LivenessProbeIndex,
			disable: func(cfg *ProbesConfig) {
				cfg.LivenessProbeHTTPSrv.HealthCheckLivenessEnabled = false
			},
			add: func(checker *httpHealthChecker, cfg *ProbesConfig, units ...probeStatesService) error {
				return checker.AddLivenessProbeChecker(cfg.GetLivenessParams(), units...)
			},
		},
		{
			name:     "readiness probe",
			probeIdx: RedinessProbeIndex,
			disable: func(cfg *ProbesConfig) {
				cfg.RedinessProbeHTTPSrv.HealthCheckReadinessEnabled = false
			},
			add: func(checker *httpHealthChecker, cfg *ProbesConfig, units ...probeStatesService) error {
				return checker.AddRedinessProbeUnit(cfg.GetReadinessParams(), units...)
			},
		},
		{
			name:     "startup probe",
			probeIdx: StartupProbeIndex,
			disable: func(cfg *ProbesConfig) {
				cfg.StartupProbeHTTPSrv.HealthCheckStartupEnabled = false
			},
			add: func(checker *httpHealthChecker, cfg *ProbesConfig, units ...probeStatesService) error {
				return checker.AddStartupProbeUnit(cfg.GetStartupParams(), units...)
			},
		},
	}

	probeAt := func(t *testing.T, checker *httpHealthChecker, probeIdx ProbeIndex) *probeUnit {
		t.Helper()

		probe, ok := checker.probes[probeIdx].(*probeUnit)
		if !ok {
			t.Fatalf("expected *probeUnit at probe index %d, got %T", probeIdx, checker.probes[probeIdx])
		}

		return probe
	}

	for _, testCase := range tests {
		t.Run(testCase.name+" accepts zero states units", func(t *testing.T) {
			cfg := newTestProbesConfig()
			checker := NewHTTPHealthChecker(newStubErrFmt(), log.New(io.Discard, "", 0), cfg)

			err := testCase.add(checker, cfg)
			if err != nil {
				t.Fatalf("add probe without states units: %v", err)
			}

			probe := probeAt(t, checker, testCase.probeIdx)

			if len(probe.probeHandler.workers) != 0 {
				t.Fatalf("expected zero registered units, got %d", len(probe.probeHandler.workers))
			}
		})

		t.Run(testCase.name+" accepts a single states unit", func(t *testing.T) {
			cfg := newTestProbesConfig()
			checker := NewHTTPHealthChecker(newStubErrFmt(), log.New(io.Discard, "", 0), cfg)

			err := testCase.add(checker, cfg, NewProbeStatesUnit(newStubErrFmt()))
			if err != nil {
				t.Fatalf("add probe with one states unit: %v", err)
			}

			probe := probeAt(t, checker, testCase.probeIdx)

			const wantUnits = 1

			if len(probe.probeHandler.workers) != wantUnits {
				t.Fatalf("expected %d registered unit, got %d", wantUnits, len(probe.probeHandler.workers))
			}
		})

		t.Run(testCase.name+" accepts multiple states units", func(t *testing.T) {
			cfg := newTestProbesConfig()
			checker := NewHTTPHealthChecker(newStubErrFmt(), log.New(io.Discard, "", 0), cfg)

			err := testCase.add(checker, cfg,
				NewProbeStatesUnit(newStubErrFmt()),
				NewProbeStatesUnit(newStubErrFmt()),
			)
			if err != nil {
				t.Fatalf("add probe with two states units: %v", err)
			}

			probe := probeAt(t, checker, testCase.probeIdx)

			const wantUnits = 2

			if len(probe.probeHandler.workers) != wantUnits {
				t.Fatalf("expected %d registered units, got %d", wantUnits, len(probe.probeHandler.workers))
			}
		})

		t.Run(testCase.name+" propagates states unit registration error", func(t *testing.T) {
			cfg := newTestProbesConfig()
			checker := NewHTTPHealthChecker(newStubErrFmt(), log.New(io.Discard, "", 0), cfg)

			err := testCase.add(checker, cfg, nil)
			if !errors.Is(err, ErrProbeStatesUnitNil) {
				t.Fatalf("expected ErrProbeStatesUnitNil, got %v", err)
			}

			// A failed registration must not settle the probe slot.
			if checker.probes[testCase.probeIdx] != nil {
				t.Fatalf("expected probe slot %d to stay unset after failed registration", testCase.probeIdx)
			}
		})

		t.Run(testCase.name+" rejects disabled probe", func(t *testing.T) {
			cfg := newTestProbesConfig()
			testCase.disable(cfg)

			checker := NewHTTPHealthChecker(newStubErrFmt(), log.New(io.Discard, "", 0), cfg)

			err := testCase.add(checker, cfg, NewProbeStatesUnit(newStubErrFmt()))
			if !errors.Is(err, ErrProbeTypeNotEnabled) {
				t.Fatalf("expected ErrProbeTypeNotEnabled, got %v", err)
			}
		})

		t.Run(testCase.name+" rejects already settled probe", func(t *testing.T) {
			cfg := newTestProbesConfig()
			checker := NewHTTPHealthChecker(newStubErrFmt(), log.New(io.Discard, "", 0), cfg)

			err := testCase.add(checker, cfg, NewProbeStatesUnit(newStubErrFmt()))
			if err != nil {
				t.Fatalf("add probe first time: %v", err)
			}

			err = testCase.add(checker, cfg, NewProbeStatesUnit(newStubErrFmt()))
			if !errors.Is(err, ErrProbeAlreadySettled) {
				t.Fatalf("expected ErrProbeAlreadySettled, got %v", err)
			}
		})
	}
}
