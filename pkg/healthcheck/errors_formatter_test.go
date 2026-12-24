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
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestErrFmt_ErrorWrapChainAndMessageFormat(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	base := errors.New("base failure")

	wrapped := formatter.Error(base, "detail one", "detail two")
	if wrapped.Error() != "base failure: detail one-detail two" {
		t.Fatalf("Error() = %q, want %q", wrapped.Error(), "base failure: detail one-detail two")
	}

	if !errors.Is(wrapped, base) {
		t.Fatalf("Error() = %v, want wrap of base", wrapped)
	}

	only := formatter.ErrorOnly(base, "detail one", "detail two")
	if only.Error() != "base failure: detail one-detail two" {
		t.Fatalf("ErrorOnly() = %q, want %q", only.Error(), "base failure: detail one-detail two")
	}

	if !errors.Is(only, base) {
		t.Fatalf("ErrorOnly() = %v, want wrap of base", only)
	}
}

func TestErrFmt_ErrorfFormatsDetail(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	base := errors.New("base failure")
	wrapped := formatter.Errorf(base, "probe %q failed after %d attempts", "liveness", 3)

	wantDetail := `probe "liveness" failed after 3 attempts`
	if !strings.Contains(wrapped.Error(), wantDetail) {
		t.Fatalf("Errorf() = %q, want formatted detail %q", wrapped.Error(), wantDetail)
	}

	if !strings.HasPrefix(wrapped.Error(), "base failure: ") {
		t.Fatalf("Errorf() = %q, want message starting with base error", wrapped.Error())
	}

	if !errors.Is(wrapped, base) {
		t.Fatalf("Errorf() = %v, want wrap of base", wrapped)
	}
}

func TestErrFmt_CodeExtraction(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	base := formatter.NewErrorWithCode("broken probe", 42)
	if got := formatter.ErrorGetCode(base); got != 42 {
		t.Fatalf("ErrorGetCode() = %d, want 42", got)
	}

	if got := formatter.ErrGetCode(base); got != 42 {
		t.Fatalf("ErrGetCode() = %d, want 42", got)
	}

	plain := errors.New("no code here")
	if got := formatter.ErrorGetCode(plain); got != -1 {
		t.Fatalf("ErrorGetCode(plain) = %d, want -1", got)
	}

	if got := formatter.ErrGetCode(plain); got != -1 {
		t.Fatalf("ErrGetCode(plain) = %d, want -1", got)
	}

	wrapped := formatter.Error(base, "check probe", "liveness")
	if got := formatter.ErrorGetCode(wrapped); got != 42 {
		t.Fatalf("ErrorGetCode(wrapped) = %d, want 42", got)
	}

	if !errors.Is(wrapped, base) {
		t.Fatalf("wrapped error %v does not match base %v", wrapped, base)
	}

	var coded *codedError
	if !errors.As(wrapped, &coded) {
		t.Fatalf("errors.As() did not find codedError in the wrap chain of %v", wrapped)
	}

	if coded.code != 42 {
		t.Fatalf("errors.As() extracted code %d, want 42", coded.code)
	}

	reWrapped := formatter.ErrWithCode(wrapped, 43)
	if got := formatter.ErrGetCode(reWrapped); got != 43 {
		t.Fatalf("ErrGetCode(re-wrapped) = %d, want 43", got)
	}

	if !errors.Is(reWrapped, base) {
		t.Fatalf("re-wrapped error %v does not match base %v", reWrapped, base)
	}
}

func TestErrFmt_CodeIsOneOf(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	err := formatter.ErrWithCode(errors.New("probe failure"), 7)

	if code, ok := formatter.ErrorCodeIsOneOf(err, 1, 7, 9); !ok || code != 7 {
		t.Fatalf("ErrorCodeIsOneOf() = (%d, %v), want (7, true)", code, ok)
	}

	if code, ok := formatter.ErrCodeIsOneOf(err, 1, 7, 9); !ok || code != 7 {
		t.Fatalf("ErrCodeIsOneOf() = (%d, %v), want (7, true)", code, ok)
	}

	if code, ok := formatter.ErrorCodeIsOneOf(err, 1, 2, 3); ok || code != -1 {
		t.Fatalf("ErrorCodeIsOneOf() = (%d, %v), want (-1, false)", code, ok)
	}

	if code, ok := formatter.ErrCodeIsOneOf(err, 1, 2, 3); ok || code != -1 {
		t.Fatalf("ErrCodeIsOneOf() = (%d, %v), want (-1, false)", code, ok)
	}

	plain := errors.New("no code")
	if code, ok := formatter.ErrorCodeIsOneOf(plain, 7); ok || code != -1 {
		t.Fatalf("ErrorCodeIsOneOf(plain) = (%d, %v), want (-1, false)", code, ok)
	}
}

func TestErrFmt_ErrWithCodeNil(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	if got := formatter.ErrWithCode(nil, 42); got != nil {
		t.Fatalf("ErrWithCode(nil, 42) = %v, want nil", got)
	}
}

func TestErrFmt_NoWrapKeepsErrorUnchanged(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	src := errors.New("source")

	if got := formatter.ErrNoWrap(src); !errors.Is(got, src) {
		t.Fatalf("ErrNoWrap() = %v, want the same error", got)
	}

	if got := formatter.ErrorNoWrap(src); !errors.Is(got, src) {
		t.Fatalf("ErrorNoWrap() = %v, want the same error", got)
	}

	wrapped := formatter.Error(src, "detail")
	if got := formatter.ErrNoWrap(wrapped); !errors.Is(got, src) {
		t.Fatalf("ErrNoWrap() = %v, want errors.Is to be preserved", got)
	}
}

func TestErrFmt_NewErrorConstructors(t *testing.T) {
	t.Parallel()

	formatter := newErrFmt()

	joined := formatter.NewError("alpha", "beta")
	if joined.Error() != "alpha-beta" {
		t.Fatalf("NewError() = %q, want %q", joined.Error(), "alpha-beta")
	}

	formatted := formatter.NewErrorf("value %d", 5)
	if formatted.Error() != "value 5" {
		t.Fatalf("NewErrorf() = %q, want %q", formatted.Error(), "value 5")
	}

	wrapped := formatter.Errorf(errors.New("base"), "push %q", "label")
	if !strings.Contains(wrapped.Error(), `push "label"`) {
		t.Fatalf("Errorf() = %q, want formatted detail", wrapped.Error())
	}
}

func TestDefaultErrorsFmtSvcImplementsInterface(t *testing.T) {
	t.Parallel()

	if defaultErrorsFmtSvc == nil {
		t.Fatal("defaultErrorsFmtSvc is nil")
	}

	err := defaultErrorsFmtSvc.NewErrorWithCode("default formatter probe", 1)
	if got := defaultErrorsFmtSvc.ErrorGetCode(err); got != 1 {
		t.Fatalf("ErrorGetCode() = %d, want 1", got)
	}

	wrapped := defaultErrorsFmtSvc.Error(err, "probe", "liveness")
	if !errors.Is(wrapped, err) {
		t.Fatalf("Error() = %v, want wrap of coded error", wrapped)
	}

	if got := defaultErrorsFmtSvc.ErrGetCode(wrapped); got != 1 {
		t.Fatalf("ErrGetCode() = %d, want 1", got)
	}

	if got := defaultErrorsFmtSvc.ErrWithCode(nil, 1); got != nil {
		t.Fatalf("ErrWithCode(nil, 1) = %v, want nil", got)
	}

	msg := fmt.Sprintf("%v", wrapped)
	if !strings.Contains(msg, "probe-liveness") {
		t.Fatalf("wrapped message = %q, want joined details", msg)
	}
}
