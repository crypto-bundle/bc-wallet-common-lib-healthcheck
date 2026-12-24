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
	"encoding/json"
	"errors"
	"testing"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

func assertStringKey(t *testing.T, obj map[string]any, key string) string {
	t.Helper()

	rawValue, ok := obj[key]
	if !ok {
		t.Fatalf("expected key %q in JSON object, got keys %v", key, objectKeys(obj))
	}

	strValue, ok := rawValue.(string)
	if !ok {
		t.Fatalf("expected key %q to hold a string, got %T", key, rawValue)
	}

	return strValue
}

func objectKeys(obj map[string]any) []string {
	keys := make([]string, 0, len(obj))
	for key := range obj {
		keys = append(keys, key)
	}

	return keys
}

func TestProbeStatusReport_JSONFormat(t *testing.T) {
	unit := NewProbeStatesUnit(newStubErrFmt())
	pool := newTestStatesPool(t)

	err := unit.RegisterStatesPool("network", pool)
	if err != nil {
		t.Fatalf("register bucket: %v", err)
	}

	err = unit.RegisterStatesPool("database", pool)
	if err != nil {
		t.Fatalf("register bucket: %v", err)
	}

	err = pool.Push("network", gen.String("all good"))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	err = pool.Push("database", gen.Err(errors.New("connection refused")))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	raw, err := json.Marshal(unit.GetStatus())
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}

	var decoded map[string]any

	err = json.Unmarshal(raw, &decoded)
	if err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}

	if len(decoded) != 3 {
		t.Fatalf("expected exactly 3 top-level keys, got %v", objectKeys(decoded))
	}

	if status := assertStringKey(t, decoded, "status"); status != AppUnHealthyMessage {
		t.Fatalf("expected top-level status %q, got %q", AppUnHealthyMessage, status)
	}

	assertStringKey(t, decoded, "probe_name")

	data, ok := decoded["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected key %q to hold an object", "data")
	}

	if len(data) != 2 {
		t.Fatalf("expected 2 bucket entries, got %d", len(data))
	}

	assertBucketJSON(t, data, "network", AppHealthyMessage, "all good")
	assertBucketJSON(t, data, "database", AppUnHealthyMessage, "connection refused")
}

// assertBucketJSON asserts that the data object holds one bucket report under
// the bucket name with the expected status and top-of-stack value.
func assertBucketJSON(t *testing.T, data map[string]any, bucketName string, expectedStatus string, expectedValue string) {
	t.Helper()

	rawBucket, ok := data[bucketName]
	if !ok {
		t.Fatalf("expected bucket %q in data object, got keys %v", bucketName, objectKeys(data))
	}

	bucket, ok := rawBucket.(map[string]any)
	if !ok {
		t.Fatalf("expected bucket %q to hold a JSON object, got %T", bucketName, rawBucket)
	}

	if len(bucket) != 3 {
		t.Fatalf("expected exactly 3 bucket keys, got %v", objectKeys(bucket))
	}

	if name := assertStringKey(t, bucket, "name"); name != bucketName {
		t.Fatalf("expected bucket name %q, got %q", bucketName, name)
	}

	if status := assertStringKey(t, bucket, "status"); status != expectedStatus {
		t.Fatalf("expected bucket status %q, got %q", expectedStatus, status)
	}

	rawValues, ok := bucket["values"]
	if !ok {
		t.Fatalf("expected key %q in bucket %q", "values", bucketName)
	}

	values, ok := rawValues.(map[string]any)
	if !ok {
		t.Fatalf("expected key %q to hold an object", "values")
	}

	rawValue, ok := values[bucketName]
	if !ok {
		t.Fatalf("expected values record keyed by bucket name %q, got keys %v", bucketName, objectKeys(values))
	}

	valueObj, ok := rawValue.(map[string]any)
	if !ok {
		t.Fatalf("expected values record of bucket %q to hold a JSON object, got %T", bucketName, rawValue)
	}

	if len(valueObj) != 3 {
		t.Fatalf("expected exactly 3 value keys, got %v", objectKeys(valueObj))
	}

	if fieldName := assertStringKey(t, valueObj, "field_name"); fieldName != bucketName {
		t.Fatalf("expected field_name %q, got %q", bucketName, fieldName)
	}

	if fieldValue := assertStringKey(t, valueObj, "field_value"); fieldValue != expectedValue {
		t.Fatalf("expected field_value %q, got %q", expectedValue, fieldValue)
	}

	if status := assertStringKey(t, valueObj, "status"); status != expectedStatus {
		t.Fatalf("expected value status %q, got %q", expectedStatus, status)
	}
}
