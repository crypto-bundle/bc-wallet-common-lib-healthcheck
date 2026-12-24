//nolint:goheader // banner year range 2024-2026 follows the library reference; repo template pins the 2022- prefix
// MIT NON-AI License
//
// Copyright (c) 2024-2026 Aleksei Kotelnikov(gudron2s@gmail.com)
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
	"io"
	"log"
	"testing"
)

func TestNewHTTPHealthChecker_ErrorFormatterSelection(t *testing.T) {
	logger := log.New(io.Discard, "", 0)

	t.Run("keeps a non-nil custom formatter", func(t *testing.T) {
		customFmt := newStubErrFmt()

		checker := NewHTTPHealthChecker(customFmt, logger, newTestProbesConfig())
		if checker.e != customFmt {
			t.Fatalf("expected the custom formatter to be preserved, got %T", checker.e)
		}
	})

	t.Run("falls back to the default formatter on nil", func(t *testing.T) {
		checker := NewHTTPHealthChecker(nil, logger, newTestProbesConfig())
		if checker.e != defaultErrorsFmtSvc {
			t.Fatalf("expected the default formatter fallback, got %T", checker.e)
		}
	})
}

func TestNewProbeStatesUnit_ErrorFormatterSelection(t *testing.T) {
	t.Run("keeps a non-nil custom formatter", func(t *testing.T) {
		customFmt := newStubErrFmt()

		unit := NewProbeStatesUnit(customFmt)
		if unit.e != customFmt {
			t.Fatalf("expected the custom formatter to be preserved, got %T", unit.e)
		}
	})

	t.Run("falls back to the default formatter on nil", func(t *testing.T) {
		unit := NewProbeStatesUnit(nil)
		if unit.e != defaultErrorsFmtSvc {
			t.Fatalf("expected the default formatter fallback, got %T", unit.e)
		}
	})
}

func TestNewHTPProbeCheckerServer_ErrorFormatterSelection(t *testing.T) {
	cfg := &unitConfig{HTTPPath: "/probe", ProbeName: testProbeName}
	logger := log.New(io.Discard, "", 0)

	t.Run("keeps a non-nil custom formatter", func(t *testing.T) {
		customFmt := newStubErrFmt()

		probe := newHTPProbeCheckerServer(customFmt, logger, cfg)
		if probe.e != customFmt {
			t.Fatalf("expected the custom formatter to be preserved, got %T", probe.e)
		}
	})

	t.Run("falls back to the default formatter on nil", func(t *testing.T) {
		probe := newHTPProbeCheckerServer(nil, logger, cfg)
		if probe.e != defaultErrorsFmtSvc {
			t.Fatalf("expected the default formatter fallback, got %T", probe.e)
		}
	})
}

func TestNewHTTPHandler_ErrorFormatterSelection(t *testing.T) {
	cfg := &unitConfig{HTTPPath: "/probe", ProbeName: testProbeName}
	logger := log.New(io.Discard, "", 0)

	t.Run("keeps a non-nil custom formatter", func(t *testing.T) {
		customFmt := newStubErrFmt()

		handler := newHTTPHandler(customFmt, logger, cfg)
		if handler.e != customFmt {
			t.Fatalf("expected the custom formatter to be preserved, got %T", handler.e)
		}
	})

	t.Run("falls back to the default formatter on nil", func(t *testing.T) {
		handler := newHTTPHandler(nil, logger, cfg)
		if handler.e != defaultErrorsFmtSvc {
			t.Fatalf("expected the default formatter fallback, got %T", handler.e)
		}
	})
}

func TestNewRecoveryMiddleware_ErrorFormatterSelection(t *testing.T) {
	logger := log.New(io.Discard, "", 0)

	t.Run("keeps a non-nil custom formatter", func(t *testing.T) {
		customFmt := newStubErrFmt()

		mw := newRecoveryMiddleware(customFmt, logger)
		if mw.e != customFmt {
			t.Fatalf("expected the custom formatter to be preserved, got %T", mw.e)
		}
	})

	t.Run("falls back to the default formatter on nil", func(t *testing.T) {
		mw := newRecoveryMiddleware(nil, logger)
		if mw.e != defaultErrorsFmtSvc {
			t.Fatalf("expected the default formatter fallback, got %T", mw.e)
		}
	})
}

func TestNewMiddleware_ErrorFormatterSelection(t *testing.T) {
	logger := log.New(io.Discard, "", 0)

	t.Run("keeps a non-nil custom formatter", func(t *testing.T) {
		customFmt := newStubErrFmt()

		mw := newMiddleware(customFmt, logger)
		if mw.e != customFmt {
			t.Fatalf("expected the custom formatter to be preserved, got %T", mw.e)
		}
	})

	t.Run("falls back to the default formatter on nil", func(t *testing.T) {
		mw := newMiddleware(nil, logger)
		if mw.e != defaultErrorsFmtSvc {
			t.Fatalf("expected the default formatter fallback, got %T", mw.e)
		}
	})
}
