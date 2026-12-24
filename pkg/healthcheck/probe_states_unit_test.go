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
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/crypto-bundle/bc-wallet-common-lib-states/pkg/states"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

var _ errorFormatterService = (*stubErrFmt)(nil)

// stubErrFmt is a package-local error formatter used by unit tests. It keeps
// the original error untouched so sentinel checks via errors.Is keep working.
type stubErrFmt struct{}

func newStubErrFmt() *stubErrFmt {
	return &stubErrFmt{}
}

func (s *stubErrFmt) ErrWithCode(err error, _ int) error {
	return err
}

func (s *stubErrFmt) NewErrorWithCode(text string, _ int) error {
	return errors.New(text)
}

func (s *stubErrFmt) ErrorGetCode(_ error) int {
	return 0
}

func (s *stubErrFmt) ErrGetCode(_ error) int {
	return 0
}

func (s *stubErrFmt) ErrorCodeIsOneOf(_ error, _ ...int) (int, bool) {
	return 0, false
}

func (s *stubErrFmt) ErrCodeIsOneOf(_ error, _ ...int) (int, bool) {
	return 0, false
}

func (s *stubErrFmt) ErrorNoWrap(err error) error {
	return err
}

func (s *stubErrFmt) ErrNoWrap(err error) error {
	return err
}

func (s *stubErrFmt) ErrorOnly(err error, _ ...string) error {
	return err
}

func (s *stubErrFmt) Error(err error, _ ...string) error {
	return err
}

func (s *stubErrFmt) Errorf(err error, _ string, _ ...interface{}) error {
	return err
}

func (s *stubErrFmt) NewError(details ...string) error {
	return errors.New(strings.Join(details, ": "))
}

func (s *stubErrFmt) NewErrorf(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

func newTestStatesPool(t *testing.T) *states.StatesPool {
	t.Helper()

	pool, err := states.NewStatesPool()
	if err != nil {
		t.Fatalf("create states pool: %v", err)
	}

	return pool
}

func findBucketReport(t *testing.T, report *probeStatusReport, name string) probeBucketReport {
	t.Helper()

	for _, bucket := range report.Data {
		if bucket.Name == name {
			return bucket
		}
	}

	t.Fatalf("bucket %q not found in probe status report", name)

	return probeBucketReport{}
}

func TestProbeStatesUnit_RegisterStatesPool(t *testing.T) {
	t.Run("successfully registers a bucket", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("network", pool)
		if err != nil {
			t.Fatalf("register bucket: %v", err)
		}
	})

	t.Run("rejects empty bucket name", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("", pool)
		if !errors.Is(err, ErrProbeStateBucketNameEmpty) {
			t.Fatalf("expected ErrProbeStateBucketNameEmpty, got %v", err)
		}
	})

	t.Run("rejects nil states pool", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())

		err := unit.RegisterStatesPool("network", nil)
		if !errors.Is(err, ErrProbeStateBucketPoolNil) {
			t.Fatalf("expected ErrProbeStateBucketPoolNil, got %v", err)
		}
	})

	t.Run("rejects duplicate bucket name", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("network", pool)
		if err != nil {
			t.Fatalf("register bucket first time: %v", err)
		}

		err = unit.RegisterStatesPool("network", pool)
		if !errors.Is(err, ErrProbeStateBucketDuplicate) {
			t.Fatalf("expected ErrProbeStateBucketDuplicate, got %v", err)
		}
	})
}

// TestProbeStatesUnit_PoolWithOwnerConfiguredCallback verifies the integration
// contract: the pool owner configures a callback closure on the pool itself
// (pool.RegisterCallback) before handing the pool to the probe; the callback
// fires on every push, and the probe independently reports the top-of-stack
// value.
func TestProbeStatesUnit_PoolWithOwnerConfiguredCallback(t *testing.T) {
	unit := NewProbeStatesUnit(newStubErrFmt())
	pool := newTestStatesPool(t)

	var receivedMu sync.Mutex

	received := make([]string, 0, 2)

	pool.RegisterCallback("network", func(field unifields.Unifielder) error {
		var value string

		err := field.MarshalToStr(&value)
		if err != nil {
			return fmt.Errorf("marshal callback field: %w", err)
		}

		receivedMu.Lock()

		received = append(received, value)

		receivedMu.Unlock()

		return nil
	})

	err := unit.RegisterStatesPool("network", pool)
	if err != nil {
		t.Fatalf("register bucket: %v", err)
	}

	for _, value := range []string{"connecting", "connected"} {
		err = pool.Push("network", gen.String(value))
		if err != nil {
			t.Fatalf("push value: %v", err)
		}
	}

	receivedMu.Lock()

	if len(received) != 2 {
		t.Fatalf("expected callback to be invoked twice, got %d invocations", len(received))
	}

	if received[0] != "connecting" || received[1] != "connected" {
		t.Fatalf("expected callback values %v, got %v", []string{"connecting", "connected"}, received)
	}

	receivedMu.Unlock()

	// The probe forms its report from the top-of-stack value independently of
	// the owner-configured callback.
	report := unit.GetStatus()
	if report.Status != AppHealthyMessage {
		t.Fatalf("expected overall status %q, got %q", AppHealthyMessage, report.Status)
	}

	bucket := findBucketReport(t, report, "network")

	value, ok := bucket.Values["network"]
	if !ok {
		t.Fatalf("expected values record keyed by bucket name %q", "network")
	}

	if value.FieldValue != "connected" {
		t.Fatalf("expected top-of-stack field value %q, got %q", "connected", value.FieldValue)
	}

	if bucket.Status != AppHealthyMessage || value.Status != AppHealthyMessage {
		t.Fatalf("expected bucket and value status %q, got bucket=%q value=%q",
			AppHealthyMessage, bucket.Status, value.Status)
	}
}

func TestProbeStatesUnit_GetStatus(t *testing.T) {
	t.Run("reports OK for a bucket with a string value on top", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("network", pool)
		if err != nil {
			t.Fatalf("register bucket: %v", err)
		}

		err = pool.Push("network", gen.String("all good"))
		if err != nil {
			t.Fatalf("push value: %v", err)
		}

		report := unit.GetStatus()
		if report.Status != AppHealthyMessage {
			t.Fatalf("expected overall status %q, got %q", AppHealthyMessage, report.Status)
		}

		bucket := findBucketReport(t, report, "network")
		if bucket.Status != AppHealthyMessage {
			t.Fatalf("expected bucket status %q, got %q", AppHealthyMessage, bucket.Status)
		}

		value, ok := bucket.Values["network"]
		if !ok {
			t.Fatalf("expected values record keyed by bucket name %q", "network")
		}

		if value.FieldName != "network" {
			t.Fatalf("expected field name %q, got %q", "network", value.FieldName)
		}

		if value.FieldValue != "all good" {
			t.Fatalf("expected field value %q, got %q", "all good", value.FieldValue)
		}

		if value.Status != AppHealthyMessage {
			t.Fatalf("expected value status %q, got %q", AppHealthyMessage, value.Status)
		}
	})

	t.Run("reports FAILED for a bucket with an error value on top", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("database", pool)
		if err != nil {
			t.Fatalf("register bucket: %v", err)
		}

		connErr := errors.New("connection refused")

		err = pool.Push("database", gen.Err(connErr))
		if err != nil {
			t.Fatalf("push value: %v", err)
		}

		report := unit.GetStatus()
		if report.Status != AppUnHealthyMessage {
			t.Fatalf("expected overall status %q, got %q", AppUnHealthyMessage, report.Status)
		}

		bucket := findBucketReport(t, report, "database")
		if bucket.Status != AppUnHealthyMessage {
			t.Fatalf("expected bucket status %q, got %q", AppUnHealthyMessage, bucket.Status)
		}

		value, ok := bucket.Values["database"]
		if !ok {
			t.Fatalf("expected values record keyed by bucket name %q", "database")
		}

		if value.FieldValue != connErr.Error() {
			t.Fatalf("expected field value %q, got %q", connErr.Error(), value.FieldValue)
		}

		if value.Status != AppUnHealthyMessage {
			t.Fatalf("expected value status %q, got %q", AppUnHealthyMessage, value.Status)
		}
	})

	t.Run("reports FAILED for a bucket without any pushed value", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("queue", pool)
		if err != nil {
			t.Fatalf("register bucket: %v", err)
		}

		// No pushes and no callback registrations: the named stack does not
		// exist in the pool yet, so GetTop deterministically fails with
		// ErrUnknownState and the bucket takes the FAILED branch.
		_, err = pool.GetTop("queue")
		if !errors.Is(err, states.ErrUnknownState) {
			t.Fatalf("expected ErrUnknownState from GetTop, got %v", err)
		}

		report := unit.GetStatus()
		if report.Status != AppUnHealthyMessage {
			t.Fatalf("expected overall status %q, got %q", AppUnHealthyMessage, report.Status)
		}

		bucket := findBucketReport(t, report, "queue")
		if bucket.Status != AppUnHealthyMessage {
			t.Fatalf("expected bucket status %q, got %q", AppUnHealthyMessage, bucket.Status)
		}

		value, ok := bucket.Values["queue"]
		if !ok {
			t.Fatalf("expected values record keyed by bucket name %q", "queue")
		}

		if value.FieldValue != "" {
			t.Fatalf("expected empty field value, got %q", value.FieldValue)
		}

		if value.Status != AppUnHealthyMessage {
			t.Fatalf("expected value status %q, got %q", AppUnHealthyMessage, value.Status)
		}
	})

	t.Run("reports FAILED for a bucket with a non-string value on top", func(t *testing.T) {
		unit := NewProbeStatesUnit(newStubErrFmt())
		pool := newTestStatesPool(t)

		err := unit.RegisterStatesPool("workers", pool)
		if err != nil {
			t.Fatalf("register bucket: %v", err)
		}

		err = pool.Push("workers", gen.Int(42))
		if err != nil {
			t.Fatalf("push value: %v", err)
		}

		report := unit.GetStatus()

		bucket := findBucketReport(t, report, "workers")
		if bucket.Status != AppUnHealthyMessage {
			t.Fatalf("expected bucket status %q, got %q", AppUnHealthyMessage, bucket.Status)
		}

		value, ok := bucket.Values["workers"]
		if !ok {
			t.Fatalf("expected values record keyed by bucket name %q", "workers")
		}

		if value.FieldValue != "" {
			t.Fatalf("expected empty field value, got %q", value.FieldValue)
		}

		if value.Status != AppUnHealthyMessage {
			t.Fatalf("expected value status %q, got %q", AppUnHealthyMessage, value.Status)
		}
	})
}

func TestProbeStatesUnit_GetStatus_MultiplePoolsAndBuckets(t *testing.T) {
	unit := NewProbeStatesUnit(newStubErrFmt())
	poolAlpha := newTestStatesPool(t)
	poolBeta := newTestStatesPool(t)

	for _, bucketName := range []string{"alpha-one", "alpha-two"} {
		err := unit.RegisterStatesPool(bucketName, poolAlpha)
		if err != nil {
			t.Fatalf("register bucket %q: %v", bucketName, err)
		}
	}

	err := unit.RegisterStatesPool("beta-one", poolBeta)
	if err != nil {
		t.Fatalf("register bucket %q: %v", "beta-one", err)
	}

	err = poolAlpha.Push("alpha-one", gen.String("alpha one ready"))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	err = poolAlpha.Push("alpha-two", gen.String("alpha two ready"))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	err = poolBeta.Push("beta-one", gen.Err(errors.New("beta one starting")))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	report := unit.GetStatus()
	if report.Status != AppUnHealthyMessage {
		t.Fatalf("expected overall status %q, got %q", AppUnHealthyMessage, report.Status)
	}

	if len(report.Data) != 3 {
		t.Fatalf("expected 3 bucket reports, got %d", len(report.Data))
	}

	for _, bucketName := range []string{"alpha-one", "alpha-two"} {
		bucket := findBucketReport(t, report, bucketName)
		if bucket.Status != AppHealthyMessage {
			t.Fatalf("expected bucket %q status %q, got %q", bucketName, AppHealthyMessage, bucket.Status)
		}
	}

	err = poolBeta.Push("beta-one", gen.String("beta one ready"))
	if err != nil {
		t.Fatalf("push value: %v", err)
	}

	report = unit.GetStatus()
	if report.Status != AppHealthyMessage {
		t.Fatalf("expected overall status %q, got %q", AppHealthyMessage, report.Status)
	}
}

func TestProbeStatesUnit_GetStatus_EmptyRegistry(t *testing.T) {
	unit := NewProbeStatesUnit(newStubErrFmt())

	report := unit.GetStatus()
	if report.Status != AppHealthyMessage {
		t.Fatalf("expected overall status %q, got %q", AppHealthyMessage, report.Status)
	}

	if len(report.Data) != 0 {
		t.Fatalf("expected empty data map, got %d entries", len(report.Data))
	}

	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}

	if !strings.Contains(string(raw), `"data":{}`) {
		t.Fatalf("expected data to be serialised as empty JSON object, got %s", raw)
	}
}

func TestProbeStatesUnit_ConcurrentAccess(t *testing.T) {
	unit := NewProbeStatesUnit(newStubErrFmt())
	pool := newTestStatesPool(t)

	const workerCount = 8

	const pushCount = 16

	var wg sync.WaitGroup

	for workerIdx := range workerCount {
		wg.Add(1)

		go func(workerIdx int) {
			defer wg.Done()

			bucketName := fmt.Sprintf("bucket-%d", workerIdx)

			err := unit.RegisterStatesPool(bucketName, pool)
			if err != nil {
				t.Errorf("register bucket %q: %v", bucketName, err)

				return
			}

			for pushIdx := range pushCount {
				err = pool.Push(bucketName, gen.String(fmt.Sprintf("value-%d-%d", workerIdx, pushIdx)))
				if err != nil {
					t.Errorf("push value: %v", err)

					return
				}

				// Interleaving reads with writes keeps the race detector busy. A
				// just-registered bucket without any pushed value is legitimately
				// FAILED, so no per-snapshot status is asserted here.
				_ = unit.GetStatus()
			}
		}(workerIdx)
	}

	wg.Wait()

	report := unit.GetStatus()
	if report.Status != AppHealthyMessage {
		t.Fatalf("expected overall status %q, got %q", AppHealthyMessage, report.Status)
	}

	if len(report.Data) != workerCount {
		t.Fatalf("expected %d bucket reports, got %d", workerCount, len(report.Data))
	}
}
