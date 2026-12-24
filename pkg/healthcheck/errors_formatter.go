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
)

var _ errorFormatterService = (*errFmt)(nil)

// ATTENTION: DO NOT USE THIS ERROR FORMATTER IN APPLICATION CODE
//
// errFmt is the internal default implementation of the crypto-bundle
// error formatter service, only for the healthcheck library. It is
// intentionally self-contained: no dependency on other formatter
// libraries. Application code injects its own formatter through
// the constructors of the healthcheck components.
type errFmt struct {
}

// codedError is an error carrying an integer code. It optionally wraps
// another error so the code survives re-wrapping through Error/Errorf.
type codedError struct {
	err  error
	text string
	code int
}

// Error renders the message with the embedded code.
func (e *codedError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("%v (code %d)", e.err, e.code)
	}

	return fmt.Sprintf("%s (code %d)", e.text, e.code)
}

// Unwrap exposes the wrapped error for errors.Is/As traversal.
func (e *codedError) Unwrap() error {
	return e.err
}

// ErrWithCode wraps err into a codedError carrying code. A nil err is
// returned as nil.
func (f *errFmt) ErrWithCode(err error, code int) error {
	if err == nil {
		return nil
	}

	//nolint:exhaustruct_v5 //it's ok - text and err are mutually exclusive by construction
	return &codedError{code: code, err: err}
}

// NewErrorWithCode creates a codedError with text and code, no wrapper.
func (f *errFmt) NewErrorWithCode(text string, code int) error {
	//nolint:exhaustruct_v5 //it's ok - text and err are mutually exclusive by construction
	return &codedError{code: code, text: text}
}

// ErrorGetCode extracts the embedded code from err, walking the wrap
// chain. Returns -1 when the error does not carry a code.
func (f *errFmt) ErrorGetCode(err error) int {
	var coded *codedError
	if errors.As(err, &coded) {
		return coded.code
	}

	return -1
}

// ErrGetCode is a short alias for ErrorGetCode.
func (f *errFmt) ErrGetCode(err error) int {
	return f.ErrorGetCode(err)
}

// ErrorCodeIsOneOf reports whether err carries a code present in codes.
// Returns the matched code, or -1 with false.
func (f *errFmt) ErrorCodeIsOneOf(err error, codes ...int) (int, bool) {
	code := f.ErrorGetCode(err)
	if code == -1 {
		return -1, false
	}

	for i := range codes {
		if codes[i] == code {
			return code, true
		}
	}

	return -1, false
}

// ErrCodeIsOneOf is a short alias for ErrorCodeIsOneOf.
func (f *errFmt) ErrCodeIsOneOf(err error, codes ...int) (int, bool) {
	return f.ErrorCodeIsOneOf(err, codes...)
}

// ErrorNoWrap is a pseudo-wrap function, must be used in case of linter warnings.
func (f *errFmt) ErrorNoWrap(err error) error {
	return f.ErrNoWrap(err)
}

// ErrNoWrap is a short alias for ErrorNoWrap.
func (f *errFmt) ErrNoWrap(err error) error {
	return err
}

// ErrorOnly wraps err with details joined by "-", without extra data.
func (f *errFmt) ErrorOnly(err error, details ...string) error {
	return fmt.Errorf("%w: %s", err, strings.Join(details, "-"))
}

// Error wraps err with details joined by "-".
func (f *errFmt) Error(err error, details ...string) error {
	return fmt.Errorf("%w: %s", err, strings.Join(details, "-"))
}

// Errorf wraps err with a formatted detail message.
func (f *errFmt) Errorf(err error, format string, args ...interface{}) error {
	return f.ErrorOnly(err, fmt.Sprintf(format, args...))
}

//nolint:err113 // the formatter is the designated factory for dynamic errors
func (f *errFmt) NewError(details ...string) error {
	return fmt.Errorf("%s", strings.Join(details, "-"))
}

//nolint:err113 // the formatter is the designated factory for dynamic errors
func (f *errFmt) NewErrorf(format string, args ...interface{}) error {
	return fmt.Errorf("%s", strings.Join([]string{fmt.Sprintf(format, args...)}, "-"))
}

// newErrFmt returns the default error formatter instance.
func newErrFmt() *errFmt {
	return &errFmt{}
}
