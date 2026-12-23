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
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"
)

// JSON key constants for self-describing payloads.
const (
	jsonKey     = "_type"
	jsonValKey  = "_value"
	typeStrInt  = "int"
	typeStrUint = "uint"
)

// valueType identifies the stored datatype inside a unifiedValue instance.
type valueType uint8

const (
	valueEmpty   valueType = iota
	valueString            // string
	valueInt               // int
	valueInt8              // int8
	valueInt16             // int16
	valueInt32             // int32
	valueInt64             // int64
	valueUint              // uint
	valueUint8             // uint8
	valueUint16            // uint16
	valueUint32            // uint32
	valueUint64            // uint64
	valueFloat32           // float32
	valueFloat64           // float64
	valueError             // error
	valueTime              // time.Time
)

var (
	errUnmarshalTypeField       = errors.New("_type field missing or invalid")
	errMarshalFailed            = errors.New("failed to marshal internal object")
	errDynamicErrorConstruction = errors.New("dynamic error message construction")
)

// unifiedValue is an unexported container holding exactly one typed value.
// Inspired by go.uber.org/zap/zapcore.Field — uses flat storage with a discriminator tag.
type unifiedValue struct {
	err    error
	time   time.Time
	string string
	i64    int64
	u64    uint64
	f64    float64
	type_  valueType
}

// ─── JSON marshalling ──────────────────────────────────────────────────────

//nolint:gochecknoglobals,fieldalignment // immutable dispatch table; required by cyclop constraint
var marshalBuilders = []struct {
	typ  valueType
	name string
	fn   func(*unifiedValue) any
}{
	{valueString, "string", func(u *unifiedValue) any { return u.string }},
	{valueInt, typeStrInt, func(u *unifiedValue) any { return int(u.i64) }},
	{valueInt8, "int8", func(u *unifiedValue) any { return int8(u.i64) }},
	{valueInt16, "int16", func(u *unifiedValue) any { return int16(u.i64) }},
	{valueInt32, "int32", func(u *unifiedValue) any { return int32(u.i64) }},
	{valueInt64, "int64", func(u *unifiedValue) any { return u.i64 }},
	{valueUint, typeStrUint, func(u *unifiedValue) any { return uint(u.u64) }},
	{valueUint8, "uint8", func(u *unifiedValue) any { return uint8(u.u64) }},
	{valueUint16, "uint16", func(u *unifiedValue) any { return uint16(u.u64) }},
	{valueUint32, "uint32", func(u *unifiedValue) any { return uint32(u.u64) }},
	{valueUint64, "uint64", func(u *unifiedValue) any { return u.u64 }},
	{valueFloat32, "float32", func(u *unifiedValue) any { return float32(u.f64) }},
	{valueFloat64, "float64", func(u *unifiedValue) any { return u.f64 }},
	{valueError, "error", func(u *unifiedValue) any { return u.err.Error() }},
	{valueTime, "time", func(u *unifiedValue) any { return u.time }},
}

// MarshalJSON serialises the stored value into a self-describing JSON object
// that includes a discriminator alongside the concrete value.
func (u *unifiedValue) MarshalJSON() ([]byte, error) {
	if u == nil || u.type_ == valueEmpty {
		return []byte("null"), nil
	}

	for _, builder := range marshalBuilders {
		if u.type_ != builder.typ {
			continue
		}

		obj := map[string]any{
			jsonKey:    builder.name,
			jsonValKey: builder.fn(u),
		}

		data, err := json.Marshal(obj)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errMarshalFailed, err)
		}

		return data, nil
	}

	return nil, fmt.Errorf("%w: %d", ErrUnsupportedType, u.type_)
}

// parseFn reconstructs a value from its JSON bytes for a given type name.
type parseFn func([]byte, *unifiedValue) error

//nolint:gochecknoglobals,fieldalignment // immutable dispatch table needed by cyclop constraint
var unmarshalParsers = map[string]parseFn{
	"string": func(d []byte, valContainer *unifiedValue) error {
		if err := json.Unmarshal(d, &valContainer.string); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.type_ = valueString

		return nil
	},
	typeStrInt: func(d []byte, valContainer *unifiedValue) error {
		var v int
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.i64 = int64(v)
		valContainer.type_ = valueInt

		return nil
	},
	"int8": func(d []byte, valContainer *unifiedValue) error {
		var v int8
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.i64 = int64(v)
		valContainer.type_ = valueInt8

		return nil
	},
	"int16": func(d []byte, valContainer *unifiedValue) error {
		var v int16
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.i64 = int64(v)
		valContainer.type_ = valueInt16

		return nil
	},
	"int32": func(d []byte, valContainer *unifiedValue) error {
		var v int32
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.i64 = int64(v)
		valContainer.type_ = valueInt32

		return nil
	},
	"int64": func(d []byte, valContainer *unifiedValue) error {
		v, err := strconv.ParseInt(string(d), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.i64 = v
		valContainer.type_ = valueInt64

		return nil
	},
	typeStrUint: func(d []byte, valContainer *unifiedValue) error {
		var v uint
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.u64 = uint64(v)
		valContainer.type_ = valueUint

		return nil
	},
	"uint8": func(d []byte, valContainer *unifiedValue) error {
		var v uint8
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.u64 = uint64(v)
		valContainer.type_ = valueUint8

		return nil
	},
	"uint16": func(d []byte, valContainer *unifiedValue) error {
		var v uint16
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.u64 = uint64(v)
		valContainer.type_ = valueUint16

		return nil
	},
	"uint32": func(d []byte, valContainer *unifiedValue) error {
		var v uint32
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.u64 = uint64(v)
		valContainer.type_ = valueUint32

		return nil
	},
	"uint64": func(d []byte, valContainer *unifiedValue) error {
		v, err := strconv.ParseUint(string(d), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.u64 = v
		valContainer.type_ = valueUint64

		return nil
	},
	"float32": func(d []byte, valContainer *unifiedValue) error {
		var v float32
		if err := json.Unmarshal(d, &v); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.f64 = float64(v)
		valContainer.type_ = valueFloat32

		return nil
	},
	"float64": func(d []byte, valContainer *unifiedValue) error {
		if err := json.Unmarshal(d, &valContainer.f64); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.type_ = valueFloat64

		return nil
	},
	"error": func(d []byte, valContainer *unifiedValue) error {
		var s string
		if err := json.Unmarshal(d, &s); err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.err = fmt.Errorf("%w: %s", errDynamicErrorConstruction, s)
		valContainer.type_ = valueError

		return nil
	},
	"time": func(d []byte, valContainer *unifiedValue) error {
		t, err := time.Parse(time.RFC3339Nano, string(d))
		if err != nil {
			return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
		}

		valContainer.time = t
		valContainer.type_ = valueTime

		return nil
	},
}

// UnmarshalJSON reconstructs a unifiedValue from the JSON produced by MarshalJSON.
func (u *unifiedValue) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		u.type_ = valueEmpty

		return nil
	}

	var wrapper map[string]any
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return fmt.Errorf("%w: %w", errUnmarshalTypeField, err)
	}

	typ, ok := wrapper[jsonKey].(string)
	if !ok {
		return errUnmarshalTypeField
	}

	delete(wrapper, jsonKey)
	valBytes, _ := json.Marshal(wrapper[jsonValKey]) //nolint:errchkjson // already validated above

	parser, found := unmarshalParsers[typ]
	if !found {
		return fmt.Errorf("%w: unsupported type %q", ErrUnsupportedType, typ)
	}

	return parser(valBytes, u)
}

// ErrUnsupportedType is returned when NewUnifiedValue receives an unsupported type.
var ErrUnsupportedType = errors.New("unsupported type for unified value")

// ErrTypeMismatch is returned by MapTo when the stored type cannot be extracted into the target.
var ErrTypeMismatch = errors.New("type mismatch: stored value cannot be mapped to target type")

// ErrNotPointer is returned by MapTo when the argument is not a pointer.
var ErrNotPointer = errors.New("target must be a pointer")

// ─── Factory & mutation ────────────────────────────────────────────────────

// NewUnifiedValue creates a new unifiedValue containing the given typed value.
// Supported types: string, int/int8/int16/int32/int64, uint/uint8/uint16/uint32/uint64,
// float32/float64, error, time.Time. Returns ErrUnsupportedType for any other kind.
//
//nolint:cyclop,funlen,nolintlint // exhaustive type-switch factory; cyclop/funlen max exceeded by necessity
func NewUnifiedValue(v any) (*unifiedValue, error) {
	if v == nil {
		return nil, ErrUnsupportedType
	}

	//nolint:exhaustruct_v5 // unifiedValue is created via constructor NewUnifiedValue; all zero-value fields are valid
	valContainer := &unifiedValue{}

	switch val := v.(type) {
	case string:
		valContainer.string = val
		valContainer.type_ = valueString
	case int:
		valContainer.i64 = int64(val)
		valContainer.type_ = valueInt
	case int8:
		valContainer.i64 = int64(val)
		valContainer.type_ = valueInt8
	case int16:
		valContainer.i64 = int64(val)
		valContainer.type_ = valueInt16
	case int32:
		valContainer.i64 = int64(val)
		valContainer.type_ = valueInt32
	case int64:
		valContainer.i64 = val
		valContainer.type_ = valueInt64
	case uint:
		valContainer.u64 = uint64(val)
		valContainer.type_ = valueUint
	case uint8:
		valContainer.u64 = uint64(val)
		valContainer.type_ = valueUint8
	case uint16:
		valContainer.u64 = uint64(val)
		valContainer.type_ = valueUint16
	case uint32:
		valContainer.u64 = uint64(val)
		valContainer.type_ = valueUint32
	case uint64:
		valContainer.u64 = val
		valContainer.type_ = valueUint64
	case float32:
		valContainer.f64 = float64(val)
		valContainer.type_ = valueFloat32
	case float64:
		valContainer.f64 = val
		valContainer.type_ = valueFloat64
	case error:
		valContainer.err = val
		valContainer.string = val.Error()
		valContainer.type_ = valueError
	case time.Time:
		valContainer.time = val
		valContainer.type_ = valueTime
	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedType, v)
	}

	return valContainer, nil
}

// SetValue overwrites the current stored value with v.
// If the current value was empty, behaves identically to NewUnifiedValue.
func (u *unifiedValue) SetValue(v any) error {
	newVal, err := NewUnifiedValue(v)
	if err != nil {
		return err
	}

	*u = *newVal

	return nil
}

// IsSet reports whether a value has been stored (type_ != valueEmpty).
func (u *unifiedValue) IsSet() bool {
	return u != nil && u.type_ != valueEmpty
}

// Type returns the valueType tag identifying the currently stored datatype.
func (u *unifiedValue) Type() valueType {
	if u == nil {
		return valueEmpty
	}

	return u.type_
}

// ─── Comparison ────────────────────────────────────────────────────────────

// equalsPrimitive checks equality for non-pointer fields (string, numeric, time).
func (u *unifiedValue) equalsPrimitive(other *unifiedValue) bool {
	switch u.type_ {
	case valueString:
		return u.string == other.string
	case valueInt, valueInt8, valueInt16, valueInt32, valueInt64:
		return u.i64 == other.i64
	case valueUint, valueUint8, valueUint16, valueUint32, valueUint64:
		return u.u64 == other.u64
	case valueFloat32, valueFloat64:
		return u.f64 == other.f64
	case valueTime:
		return u.time.Equal(other.time)
	default:
		return false
	}
}

// Equals returns true when both unifiedValue instances hold the same type
// and the same underlying value. Used by business logic to compare "before vs after" states.
func (u *unifiedValue) Equals(other *unifiedValue) bool {
	if u == nil || other == nil {
		return u == nil && other == nil
	}

	if u.type_ != other.type_ {
		return false
	}

	if u.type_ == valueError {
		// Use bidirectional Is() because we want semantic equivalence, not pointer identity.
		return (u.err == nil && other.err == nil) ||
			(u.err != nil && other.err != nil && errors.Is(u.err, other.err))
	}

	return u.equalsPrimitive(other)
}

// EqualsError reports whether the stored value is an error equal to target
// using errors.Is semantics. Returns false when nothing or a non-error is stored.
func (u *unifiedValue) EqualsError(target error) bool {
	if u == nil || u.type_ != valueError || u.err == nil || target == nil {
		return false
	}

	return errors.Is(u.err, target)
}

// ─── Extraction ────────────────────────────────────────────────────────────

// MapTo extracts the stored value into the variable pointed to by v.
// Only works in one direction: from unifiedValue → caller's variable.
// Returns ErrTypeMismatch when the stored type is incompatible with the
// pointed-to variable type, and ErrNotPointer when v itself is not a pointer.
func (u *unifiedValue) MapTo(v any) error {
	if u == nil || u.type_ == valueEmpty {
		return ErrTypeMismatch
	}

	vPtr := reflect.ValueOf(v)
	if vPtr.Kind() != reflect.Pointer {
		return ErrNotPointer
	}

	elem := vPtr.Elem()
	if !elem.CanSet() {
		return ErrNotPointer
	}

	return u.mapTyped(elem)
}

func (u *unifiedValue) mapTyped(elem reflect.Value) error {
	switch u.type_ {
	case valueError:
		if reflect.TypeOf(u.err).AssignableTo(elem.Type()) {
			elem.Set(reflect.ValueOf(u.err))

			return nil
		}
	case valueTime:
		if reflect.TypeOf(u.time).AssignableTo(elem.Type()) {
			elem.Set(reflect.ValueOf(u.time))

			return nil
		}
	}

	return u.mapPrimitive(elem)
}

// mapPrimitive handles conversion from stored numeric/string values to their
// corresponding Go variable kinds. Supports narrow-type extraction: storing
// int8 allows extracting to *int8, *int16, etc.
//
//nolint:cyclop,gocyclo,funlen,maintidx // intentional narrow-type support; all cases required for narrow-type extraction
func (u *unifiedValue) mapPrimitive(elem reflect.Value) error {
	switch u.type_ {
	case valueString:
		if elem.Kind() == reflect.String {
			elem.SetString(u.string)

			return nil
		}
	case valueInt:
		switch elem.Kind() {
		case reflect.Int:
			elem.SetInt(u.i64)

			return nil
		case reflect.Int8:
			elem.SetInt(int64(int8(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int16:
			elem.SetInt(int64(int16(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int32:
			elem.SetInt(int64(int32(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int64:
			elem.SetInt(u.i64)

			return nil
		}
	case valueInt8:
		switch elem.Kind() {
		case reflect.Int, reflect.Int8:
			elem.SetInt(int64(int8(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int16:
			elem.SetInt(int64(int16(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int32:
			elem.SetInt(int64(int32(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int64:
			elem.SetInt(int64(int8(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueInt16:
		switch elem.Kind() {
		case reflect.Int, reflect.Int16:
			elem.SetInt(int64(int16(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int8:
			elem.SetInt(int64(int8(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int32:
			elem.SetInt(int64(int32(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int64:
			elem.SetInt(int64(int16(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueInt32:
		switch elem.Kind() {
		case reflect.Int, reflect.Int32:
			elem.SetInt(int64(int32(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int8:
			elem.SetInt(int64(int8(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int16:
			elem.SetInt(int64(int16(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int64:
			elem.SetInt(int64(int32(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueInt64:
		switch elem.Kind() {
		case reflect.Int, reflect.Int64:
			elem.SetInt(u.i64)

			return nil
		case reflect.Int8:
			elem.SetInt(int64(int8(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int16:
			elem.SetInt(int64(int16(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Int32:
			elem.SetInt(int64(int32(u.i64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueUint:
		switch elem.Kind() {
		case reflect.Uint:
			elem.SetUint(u.u64)

			return nil
		case reflect.Uint8:
			elem.SetUint(uint64(uint8(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint16:
			elem.SetUint(uint64(uint16(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint32:
			elem.SetUint(uint64(uint32(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint64:
			elem.SetUint(u.u64)

			return nil
		}
	case valueUint8:
		switch elem.Kind() {
		case reflect.Uint, reflect.Uint8:
			elem.SetUint(uint64(uint8(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint16:
			elem.SetUint(uint64(uint16(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint32:
			elem.SetUint(uint64(uint32(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint64:
			elem.SetUint(uint64(uint8(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueUint16:
		switch elem.Kind() {
		case reflect.Uint, reflect.Uint16:
			elem.SetUint(uint64(uint16(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint8:
			elem.SetUint(uint64(uint8(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint32:
			elem.SetUint(uint64(uint32(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint64:
			elem.SetUint(uint64(uint16(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueUint32:
		switch elem.Kind() {
		case reflect.Uint, reflect.Uint32:
			elem.SetUint(uint64(uint32(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint8:
			elem.SetUint(uint64(uint8(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint16:
			elem.SetUint(uint64(uint16(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint64:
			elem.SetUint(uint64(uint32(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueUint64:
		switch elem.Kind() {
		case reflect.Uint, reflect.Uint64:
			elem.SetUint(u.u64)

			return nil
		case reflect.Uint8:
			elem.SetUint(uint64(uint8(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint16:
			elem.SetUint(uint64(uint16(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		case reflect.Uint32:
			elem.SetUint(uint64(uint32(u.u64))) //nolint:gosec // safe: value fits by design

			return nil
		}
	case valueFloat32:
		switch elem.Kind() {
		case reflect.Float32:
			elem.SetFloat(u.f64)

			return nil
		case reflect.Float64:
			elem.SetFloat(u.f64)

			return nil
		}
	case valueFloat64:
		if elem.Kind() == reflect.Float64 {
			elem.SetFloat(u.f64)

			return nil
		}
	}

	return ErrTypeMismatch
}
