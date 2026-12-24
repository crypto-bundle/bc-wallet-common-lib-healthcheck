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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/crypto-bundle/bc-wallet-common-lib-states/pkg/states"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

const testProbeName = "liveness_checker_unit"

func newTestHTTPHandler(t *testing.T, units ...probeStatesService) *httpHandler {
	t.Helper()

	cfg := &unitConfig{ProbeName: testProbeName}
	logger := log.New(io.Discard, "", 0)

	handler := newHTTPHandler(newStubErrFmt(), logger, cfg)

	for _, unit := range units {
		err := handler.addStatesUnit(unit)
		if err != nil {
			t.Fatalf("add states unit: %v", err)
		}
	}

	return handler
}

// newTestUnitWithBuckets registers every bucket name from bucketValues on a
// fresh unit backed by a single pool and pushes the paired value into the
// bucket. An empty value skips the push so the bucket reports FAILED.
func newTestUnitWithBuckets(t *testing.T, bucketValues map[string]string) *probeStatesUnit {
	t.Helper()

	unit := NewProbeStatesUnit(newStubErrFmt())
	pool := newTestStatesPool(t)

	for bucketName, value := range bucketValues {
		err := unit.RegisterStatesPool(bucketName, pool)
		if err != nil {
			t.Fatalf("register bucket %q: %v", bucketName, err)
		}

		if value == "" {
			continue
		}

		err = pool.Push(bucketName, gen.String(value))
		if err != nil {
			t.Fatalf("push value: %v", err)
		}
	}

	return unit
}

func performProbeRequest(t *testing.T, handler *httpHandler) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/probe", nil)

	handler.ServeHTTP(recorder, request)

	var body map[string]any

	err := json.NewDecoder(recorder.Body).Decode(&body)
	if err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	return recorder, body
}

// responseDataObject asserts that the decoded response body holds a data object
// and returns it.
func responseDataObject(t *testing.T, body map[string]any) map[string]any {
	t.Helper()

	rawData, ok := body["data"]
	if !ok {
		t.Fatalf("expected key %q in response body, got keys %v", "data", objectKeys(body))
	}

	data, ok := rawData.(map[string]any)
	if !ok {
		t.Fatalf("expected key %q to hold an object, got %T", "data", rawData)
	}

	return data
}

// bucketValueFromResponse digs the values record of one bucket out of a decoded
// probe response body: body["data"][bucketName]["values"][bucketName].
func bucketValueFromResponse(t *testing.T, body map[string]any, bucketName string) map[string]any {
	t.Helper()

	data := responseDataObject(t, body)

	rawBucket, ok := data[bucketName]
	if !ok {
		t.Fatalf("expected bucket %q in data object, got keys %v", bucketName, objectKeys(data))
	}

	bucket, ok := rawBucket.(map[string]any)
	if !ok {
		t.Fatalf("expected bucket %q to hold an object, got %T", bucketName, rawBucket)
	}

	rawValues, ok := bucket["values"]
	if !ok {
		t.Fatalf("expected key %q in bucket %q", "values", bucketName)
	}

	values, ok := rawValues.(map[string]any)
	if !ok {
		t.Fatalf("expected values of bucket %q to hold an object, got %T", bucketName, rawValues)
	}

	rawValue, ok := values[bucketName]
	if !ok {
		t.Fatalf("expected values record keyed by %q, got keys %v", bucketName, objectKeys(values))
	}

	value, ok := rawValue.(map[string]any)
	if !ok {
		t.Fatalf("expected value record of bucket %q to hold an object, got %T", bucketName, rawValue)
	}

	return value
}

func TestHTTPHandler_addStatesUnit(t *testing.T) {
	t.Run("rejects nil states unit", func(t *testing.T) {
		handler := newTestHTTPHandler(t)

		err := handler.addStatesUnit(nil)
		if !errors.Is(err, ErrProbeStatesUnitNil) {
			t.Fatalf("expected ErrProbeStatesUnitNil, got %v", err)
		}
	})

	t.Run("appends units on repeated registration", func(t *testing.T) {
		handler := newTestHTTPHandler(t)

		err := handler.addStatesUnit(NewProbeStatesUnit(newStubErrFmt()))
		if err != nil {
			t.Fatalf("add first states unit: %v", err)
		}

		err = handler.addStatesUnit(NewProbeStatesUnit(newStubErrFmt()))
		if err != nil {
			t.Fatalf("add second states unit: %v", err)
		}

		const wantUnits = 2

		if len(handler.workers) != wantUnits {
			t.Fatalf("expected %d registered units, got %d", wantUnits, len(handler.workers))
		}
	})
}

func TestHTTPHandler_ServeHTTP_AllBucketsOK(t *testing.T) {
	unit := newTestUnitWithBuckets(t, map[string]string{
		"network":  "connected",
		"database": "migrated",
	})

	recorder, body := performProbeRequest(t, newTestHTTPHandler(t, unit))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected HTTP status %d, got %d", http.StatusOK, recorder.Code)
	}

	if contentType := recorder.Header().Get("Content-Type"); !strings.Contains(contentType, "application/json") {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}

	if status, ok := body["status"].(string); !ok || status != AppHealthyMessage {
		t.Fatalf("expected response status %q, got %v", AppHealthyMessage, body["status"])
	}

	if probeName, ok := body["probe_name"].(string); !ok || probeName != testProbeName {
		t.Fatalf("expected probe_name %q, got %v", testProbeName, body["probe_name"])
	}

	data := responseDataObject(t, body)

	const wantBuckets = 2

	if len(data) != wantBuckets {
		t.Fatalf("expected %d buckets in data object, got %d", wantBuckets, len(data))
	}

	networkValue := bucketValueFromResponse(t, body, "network")
	if fieldValue := networkValue["field_value"]; fieldValue != "connected" {
		t.Fatalf("expected network field_value %q, got %v", "connected", fieldValue)
	}

	databaseValue := bucketValueFromResponse(t, body, "database")
	if fieldValue := databaseValue["field_value"]; fieldValue != "migrated" {
		t.Fatalf("expected database field_value %q, got %v", "migrated", fieldValue)
	}
}

func TestHTTPHandler_ServeHTTP_FailedBucket(t *testing.T) {
	unit := newTestUnitWithBuckets(t, map[string]string{
		"network":  "connected",
		"database": "",
	})

	pool := newTestStatesPool(t)

	err := unit.RegisterStatesPool("queue", pool)
	if err != nil {
		t.Fatalf("register bucket: %v", err)
	}

	err = pool.Push("queue", gen.Err(errors.New("connection refused")))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	recorder, body := performProbeRequest(t, newTestHTTPHandler(t, unit))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected HTTP status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}

	if status, ok := body["status"].(string); !ok || status != AppUnHealthyMessage {
		t.Fatalf("expected response status %q, got %v", AppUnHealthyMessage, body["status"])
	}

	if probeName, ok := body["probe_name"].(string); !ok || probeName != testProbeName {
		t.Fatalf("expected probe_name %q, got %v", testProbeName, body["probe_name"])
	}

	data := responseDataObject(t, body)

	const wantBuckets = 3

	if len(data) != wantBuckets {
		t.Fatalf("expected %d buckets in data object, got %d", wantBuckets, len(data))
	}

	networkValue := bucketValueFromResponse(t, body, "network")
	if status := networkValue["status"]; status != AppHealthyMessage {
		t.Fatalf("expected network value status %q, got %v", AppHealthyMessage, status)
	}

	queueValue := bucketValueFromResponse(t, body, "queue")
	if status := queueValue["status"]; status != AppUnHealthyMessage {
		t.Fatalf("expected queue value status %q, got %v", AppUnHealthyMessage, status)
	}

	if fieldValue := queueValue["field_value"]; fieldValue != "connection refused" {
		t.Fatalf("expected queue field_value %q, got %v", "connection refused", fieldValue)
	}
}

func TestHTTPHandler_ServeHTTP_EmptyHandler(t *testing.T) {
	recorder, body := performProbeRequest(t, newTestHTTPHandler(t))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected HTTP status %d, got %d", http.StatusOK, recorder.Code)
	}

	if status, ok := body["status"].(string); !ok || status != AppHealthyMessage {
		t.Fatalf("expected response status %q, got %v", AppHealthyMessage, body["status"])
	}

	data := responseDataObject(t, body)

	if len(data) != 0 {
		t.Fatalf("expected empty data object, got %d entries", len(data))
	}
}

func TestHTTPHandler_ServeHTTP_MultipleUnits(t *testing.T) {
	t.Run("reports buckets of all units when every unit is healthy", func(t *testing.T) {
		firstUnit := newTestUnitWithBuckets(t, map[string]string{
			"network": "connected",
		})
		secondUnit := newTestUnitWithBuckets(t, map[string]string{
			"database": "migrated",
		})

		recorder, body := performProbeRequest(t, newTestHTTPHandler(t, firstUnit, secondUnit))

		if recorder.Code != http.StatusOK {
			t.Fatalf("expected HTTP status %d, got %d", http.StatusOK, recorder.Code)
		}

		if status, ok := body["status"].(string); !ok || status != AppHealthyMessage {
			t.Fatalf("expected response status %q, got %v", AppHealthyMessage, body["status"])
		}

		data := responseDataObject(t, body)

		const wantBuckets = 2

		if len(data) != wantBuckets {
			t.Fatalf("expected %d buckets in data object, got %d", wantBuckets, len(data))
		}

		networkValue := bucketValueFromResponse(t, body, "network")
		if fieldValue := networkValue["field_value"]; fieldValue != "connected" {
			t.Fatalf("expected network field_value %q, got %v", "connected", fieldValue)
		}

		databaseValue := bucketValueFromResponse(t, body, "database")
		if fieldValue := databaseValue["field_value"]; fieldValue != "migrated" {
			t.Fatalf("expected database field_value %q, got %v", "migrated", fieldValue)
		}
	})

	t.Run("failed bucket in any unit fails the whole probe", func(t *testing.T) {
		firstUnit := newTestUnitWithBuckets(t, map[string]string{
			"network": "connected",
		})
		secondUnit := newTestUnitWithBuckets(t, map[string]string{
			"database": "",
		})

		recorder, body := performProbeRequest(t, newTestHTTPHandler(t, firstUnit, secondUnit))

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("expected HTTP status %d, got %d", http.StatusInternalServerError, recorder.Code)
		}

		if status, ok := body["status"].(string); !ok || status != AppUnHealthyMessage {
			t.Fatalf("expected response status %q, got %v", AppUnHealthyMessage, body["status"])
		}

		data := responseDataObject(t, body)

		const wantBuckets = 2

		if len(data) != wantBuckets {
			t.Fatalf("expected %d buckets in data object, got %d", wantBuckets, len(data))
		}

		// The healthy bucket of the other unit is still reported.
		networkValue := bucketValueFromResponse(t, body, "network")
		if status := networkValue["status"]; status != AppHealthyMessage {
			t.Fatalf("expected network value status %q, got %v", AppHealthyMessage, status)
		}

		databaseValue := bucketValueFromResponse(t, body, "database")
		if status := databaseValue["status"]; status != AppUnHealthyMessage {
			t.Fatalf("expected database value status %q, got %v", AppUnHealthyMessage, status)
		}
	})
}

func TestHTTPHandler_ServeHTTP_BucketNameCollision(t *testing.T) {
	// collisionUnit builds a unit with a single "shared" bucket holding value.
	collisionUnit := func(t *testing.T, value string) *probeStatesUnit {
		t.Helper()

		return newTestUnitWithBuckets(t, map[string]string{
			"shared": value,
		})
	}

	t.Run("last registered unit wins on bucket name collision", func(t *testing.T) {
		firstUnit := collisionUnit(t, "from-first")
		secondUnit := collisionUnit(t, "from-second")

		recorder, body := performProbeRequest(t, newTestHTTPHandler(t, firstUnit, secondUnit))

		if recorder.Code != http.StatusOK {
			t.Fatalf("expected HTTP status %d, got %d", http.StatusOK, recorder.Code)
		}

		data := responseDataObject(t, body)

		if len(data) != 1 {
			t.Fatalf("expected single bucket after collision merge, got %d", len(data))
		}

		sharedValue := bucketValueFromResponse(t, body, "shared")
		if fieldValue := sharedValue["field_value"]; fieldValue != "from-second" {
			t.Fatalf("expected collided field_value %q, got %v", "from-second", fieldValue)
		}
	})

	t.Run("failed value from the later unit wins", func(t *testing.T) {
		firstUnit := collisionUnit(t, "from-first")

		secondUnit := NewProbeStatesUnit(newStubErrFmt())
		secondPool := newTestStatesPool(t)

		err := secondUnit.RegisterStatesPool("shared", secondPool)
		if err != nil {
			t.Fatalf("register bucket: %v", err)
		}

		err = secondPool.Push("shared", gen.Err(errors.New("later unit broken")))
		if err != nil {
			t.Fatalf("push value: %v", err)
		}

		recorder, body := performProbeRequest(t, newTestHTTPHandler(t, firstUnit, secondUnit))

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("expected HTTP status %d, got %d", http.StatusInternalServerError, recorder.Code)
		}

		if status, ok := body["status"].(string); !ok || status != AppUnHealthyMessage {
			t.Fatalf("expected response status %q, got %v", AppUnHealthyMessage, body["status"])
		}

		sharedValue := bucketValueFromResponse(t, body, "shared")
		if status := sharedValue["status"]; status != AppUnHealthyMessage {
			t.Fatalf("expected collided value status %q, got %v", AppUnHealthyMessage, status)
		}

		if fieldValue := sharedValue["field_value"]; fieldValue != "later unit broken" {
			t.Fatalf("expected collided field_value %q, got %v", "later unit broken", fieldValue)
		}
	})
}

func TestHTTPHandler_ConcurrentAccess(t *testing.T) {
	handler := newTestHTTPHandler(t)

	const workerCount = 8

	const pushCount = 16

	var wg sync.WaitGroup

	for workerIdx := range workerCount {
		wg.Add(1)

		go func(workerIdx int) {
			defer wg.Done()

			bucketName := fmt.Sprintf("bucket-%d", workerIdx)

			pool, err := states.NewStatesPool()
			if err != nil {
				t.Errorf("create states pool: %v", err)

				return
			}

			unit := NewProbeStatesUnit(newStubErrFmt())

			err = unit.RegisterStatesPool(bucketName, pool)
			if err != nil {
				t.Errorf("register bucket %q: %v", bucketName, err)

				return
			}

			// Registration, pushes and serving interleave across goroutines to
			// keep the race detector busy; no per-snapshot status is asserted.
			err = handler.addStatesUnit(unit)
			if err != nil {
				t.Errorf("add states unit: %v", err)

				return
			}

			for pushIdx := range pushCount {
				err = pool.Push(bucketName, gen.String(fmt.Sprintf("value-%d-%d", workerIdx, pushIdx)))
				if err != nil {
					t.Errorf("push value: %v", err)

					return
				}

				recorder := httptest.NewRecorder()
				request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/probe", nil)

				handler.ServeHTTP(recorder, request)
			}
		}(workerIdx)
	}

	wg.Wait()

	recorder, body := performProbeRequest(t, handler)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected HTTP status %d, got %d", http.StatusOK, recorder.Code)
	}

	data := responseDataObject(t, body)

	if len(data) != workerCount {
		t.Fatalf("expected %d buckets in data object, got %d", workerCount, len(data))
	}
}
