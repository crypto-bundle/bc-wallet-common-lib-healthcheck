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
// 3. Any person or organization found to be in violation of these restrictions will be held liable
// for any damages resulting from such use.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
// DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
// OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

package healthcheck

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

var errTestError = errors.New("test error value")

func TestNewUnifiedValue_ValidTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  any
		expect valueType
	}{
		{"string", "hello", valueString},
		{"int", int(42), valueInt},
		{"int8", int8(42), valueInt8},
		{"int16", int16(42), valueInt16},
		{"int32", int32(42), valueInt32},
		{"int64", int64(42), valueInt64},
		{"uint", uint(42), valueUint},
		{"uint8", uint8(42), valueUint8},
		{"uint16", uint16(42), valueUint16},
		{"uint32", uint32(42), valueUint32},
		{"uint64", uint64(42), valueUint64},
		{"float32", float32(1.5), valueFloat32},
		{"float64", float64(1.5), valueFloat64},
		{"error", errTestError, valueError},
		{"time.Time", time.Now(), valueTime},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			val, err := NewUnifiedValue(tt.input)
			if err != nil {
				t.Fatalf("NewUnifiedValue failed: %v", err)
			}
			if val.Type() != tt.expect {
				t.Errorf("expected type %d, got %d", tt.expect, val.Type())
			}
			if !val.IsSet() {
				t.Error("expected value to be set")
			}
		})
	}
}

func TestNewUnifiedValue_NilInput(t *testing.T) {
	t.Parallel()

	val, err := NewUnifiedValue(nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}
	if val != nil {
		t.Error("expected nil value for nil input")
	}
}

func TestMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    any
		expected string
	}{
		{"string", "hello", `{"_type":"string","_value":"hello"}`},
		{"int", int(42), `{"_type":"int","_value":42}`},
		{"int64", int64(9223372036854775807), `{"_type":"int64","_value":9223372036854775807}`},
		{"uint", uint(42), `{"_type":"uint","_value":42}`},
		{"uint64", uint64(18446744073709551615), `{"_type":"uint64","_value":18446744073709551615}`},
		{"float64", float64(3.14), `{"_type":"float64","_value":3.14}`},
		{"error", errTestError, `{"_type":"error","_value":"test error value"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			val, err := NewUnifiedValue(tt.value)
			if err != nil {
				t.Fatalf("NewUnifiedValue failed: %v", err)
			}
			jsonBytes, err := val.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON failed: %v", err)
			}
			got := string(jsonBytes)
			if got != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		json      string
		expectTyp valueType
	}{
		{"string", `{"_type":"string","_value":"hello"}`, valueString},
		{"int", `{"_type":"int","_value":42}`, valueInt},
		{"int64", `{"_type":"int64","_value":9223372036854775807}`, valueInt64},
		{"uint", `{"_type":"uint","_value":42}`, valueUint},
		{"uint64", `{"_type":"uint64","_value":18446744073709551615}`, valueUint64},
		{"float64", `{"_type":"float64","_value":3.14}`, valueFloat64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var valContainer unifiedValue
			err := valContainer.UnmarshalJSON([]byte(tt.json))
			if err != nil {
				t.Fatalf("UnmarshalJSON failed: %v", err)
			}
			if valContainer.type_ != tt.expectTyp {
				t.Errorf("expected type %v, got %v", tt.expectTyp, valContainer.type_)
			}
		})
	}
}

func TestEquals_SameValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		a, b   any
		expect bool
	}{
		{"same_string", "hello", "hello", true},
		{"same_int", int(42), int(42), true},
		{"same_int64", int64(42), int64(42), true},
		{"same_uint64", uint64(42), uint64(42), true},
		{"same_float64", float64(3.14), float64(3.14), true},
		{"same_error", errTestError, errTestError, true},
		{"same_time", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a, _ := NewUnifiedValue(tt.a)
			b, _ := NewUnifiedValue(tt.b)
			result := a.Equals(b)
			if result != tt.expect {
				t.Errorf("expected Equals to be %v for same values", tt.expect)
			}
		})
	}
}

func TestEquals_DifferentValues(t *testing.T) {
	t.Parallel()

	a, _ := NewUnifiedValue("hello")
	b, _ := NewUnifiedValue("world")
	if a.Equals(b) {
		t.Error("expected Equals to be false for different values")
	}

	a2, _ := NewUnifiedValue(int(42))
	b2, _ := NewUnifiedValue(int(43))
	if a2.Equals(b2) {
		t.Error("expected Equals to be false for different int values")
	}
}

func TestMapTo_Success(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    any
		target   any
		expected any
	}{
		{"string → *string", "hello", new(string), "hello"},
		{"int → *int", int(42), new(int), 42},
		{"int8 → *int8", int8(42), new(int8), int8(42)},
		{"int16 → *int16", int16(42), new(int16), int16(42)},
		{"int32 → *int32", int32(42), new(int32), int32(42)},
		{"int64 → *int64", int64(42), new(int64), int64(42)},
		{"uint → *uint", uint(42), new(uint), uint(42)},
		{"uint8 → *uint8", uint8(42), new(uint8), uint8(42)},
		{"uint16 → *uint16", uint16(42), new(uint16), uint16(42)},
		{"uint32 → *uint32", uint32(42), new(uint32), uint32(42)},
		{"uint64 → *uint64", uint64(42), new(uint64), uint64(42)},
		{"float64 → *float64", float64(3.14), new(float64), float64(3.14)},
		{"error → *error", errTestError, new(error), errTestError},
		{"time.Time → *time.Time", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), new(time.Time), time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			val, err := NewUnifiedValue(tt.value)
			if err != nil {
				t.Fatalf("NewUnifiedValue failed: %v", err)
			}
			err = val.MapTo(tt.target)
			if err != nil {
				t.Fatalf("MapTo failed: %v", err)
			}
			// Compare via reflection
			vPtr := reflect.ValueOf(tt.target).Elem().Interface()
			if vPtr != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, vPtr)
			}
		})
	}
}

func TestMapTo_TypeMismatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  any
		target any
	}{
		{"int stored → *string", int(42), new(string)},
		{"string stored → *int", "hello", new(int)},
		{"float64 stored → *int", float64(1.5), new(int)},
		{"time stored → *string", time.Now(), new(string)},
		{"error stored → *string", errTestError, new(string)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			val, _ := NewUnifiedValue(tt.input)
			err := val.MapTo(tt.target)
			if err == nil {
				t.Fatal("expected error for type mismatch")
			}
			if !errors.Is(err, ErrTypeMismatch) {
				t.Errorf("expected ErrTypeMismatch, got %v", err)
			}
		})
	}
}

func TestMapTo_NotPointer(t *testing.T) {
	t.Parallel()

	val, _ := NewUnifiedValue("test")
	err := val.MapTo("not a pointer")
	if err == nil {
		t.Fatal("expected error when target is not a pointer")
	}
	if !errors.Is(err, ErrNotPointer) {
		t.Errorf("expected ErrNotPointer, got %v", err)
	}
}

func TestIsSet(t *testing.T) {
	t.Parallel()

	setVal, _ := NewUnifiedValue("test")
	if !setVal.IsSet() {
		t.Error("expected IsSet to be true")
	}

	emptyVal := &unifiedValue{}
	if emptyVal.IsSet() {
		t.Error("expected IsSet to be false for empty value")
	}
}

func TestSetValue(t *testing.T) {
	t.Parallel()

	val, _ := NewUnifiedValue(42)
	err := val.SetValue("new value")
	if err != nil {
		t.Fatalf("SetValue failed: %v", err)
	}
	if val.Type() != valueString {
		t.Errorf("expected type after SetValue to be string, got %v", val.Type())
	}
}

func TestEqualsError(t *testing.T) {
	t.Parallel()

	val, _ := NewUnifiedValue(errTestError)
	if !val.EqualsError(errTestError) {
		t.Error("expected EqualsError to be true")
	}

	val2, _ := NewUnifiedValue("not an error")
	if val2.EqualsError(errTestError) {
		t.Error("expected EqualsError to be false for non-error")
	}
}

func TestNilSafe(t *testing.T) {
	t.Parallel()

	var nilVal *unifiedValue
	if nilVal.IsSet() {
		t.Error("expected IsSet to be false for nil")
	}
	if nilVal.Type() != valueEmpty {
		t.Error("expected Type to be empty for nil")
	}
	if nilVal.Equals(nilVal) != true {
		t.Error("expected Equals to return true for two nil values")
	}
}
