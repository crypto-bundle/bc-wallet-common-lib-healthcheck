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
	"sync"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"

	states "github.com/crypto-bundle/bc-wallet-common-lib-states/pkg/states"
)

var (
	ErrProbeStateBucketNameEmpty = errors.New("probe state bucket name is empty")
	ErrProbeStateBucketPoolNil   = errors.New("probe state bucket states pool is nil")
	ErrProbeStateBucketDuplicate = errors.New("probe state bucket with the same name already registered")
)

var _ probeStatesService = (*probeStatesUnit)(nil)

// probeStatesUnit is a registry of named StatesPool buckets. Each registered bucket
// exposes its top-of-stack value as a single entry of the probe status report.
type probeStatesUnit struct {
	e errorFormatterService

	buckets map[string]*states.StatesPool
	mu      sync.RWMutex
}

// NewProbeStatesUnit creates an empty probe states registry. When errFmtSvc
// is nil, the package-level default formatter defaultErrorsFmtSvc is used.
func NewProbeStatesUnit(
	errFmtSvc errorFormatterService,
) *probeStatesUnit {
	if errFmtSvc == nil {
		errFmtSvc = defaultErrorsFmtSvc
	}

	return &probeStatesUnit{
		e: errFmtSvc,

		buckets: make(map[string]*states.StatesPool),
		mu:      sync.RWMutex{},
	}
}

// RegisterStatesPool validates the input and records the (name, pool) pair in
// the registry. The probe only reads top-of-stack values from the pool; any
// callback closures must be configured by the pool owner on the pool itself
// (pool.RegisterCallback) before calling RegisterStatesPool. Multiple buckets
// are registered by calling RegisterStatesPool repeatedly with different names.
func (u *probeStatesUnit) RegisterStatesPool(
	name string,
	pool *states.StatesPool,
) error {
	if name == "" {
		return u.e.Error(ErrProbeStateBucketNameEmpty)
	}

	if pool == nil {
		return u.e.Error(ErrProbeStateBucketPoolNil)
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	if _, ok := u.buckets[name]; ok {
		return u.e.Error(ErrProbeStateBucketDuplicate)
	}

	u.buckets[name] = pool

	return nil
}

// GetStatus builds a snapshot report over the registered buckets. The overall
// status is FAILED when at least one bucket is FAILED; an empty registry
// reports OK with an empty data object.
func (u *probeStatesUnit) GetStatus() *probeStatusReport {
	u.mu.RLock()
	defer u.mu.RUnlock()

	report := &probeStatusReport{
		Status:    probeStatusOK,
		ProbeName: "",
		Data:      make(map[string]probeBucketReport, len(u.buckets)),
	}

	for name, pool := range u.buckets {
		bucketReport := buildBucketReport(name, pool)
		if bucketReport.Status == probeStatusFailed {
			report.Status = probeStatusFailed
		}

		report.Data[name] = bucketReport
	}

	return report
}

// buildBucketReport reads the top value of the named stack inside the pool and
// maps it to a single-entry bucket report. A bucket always contributes exactly
// one values record keyed by the bucket name: the pool has no stack listing API
// and Unifielder values carry no name of their own.
func buildBucketReport(name string, pool *states.StatesPool) probeBucketReport {
	valueReport := probeValueReport{
		FieldName:  name,
		FieldValue: "",
		Status:     probeStatusFailed,
	}

	top, err := pool.GetTop(name)
	if err == nil && top != nil {
		valueReport = buildValueReport(name, top)
	}

	return probeBucketReport{
		Name:   name,
		Status: valueReport.Status,
		Values: map[string]probeValueReport{
			name: valueReport,
		},
	}
}

// buildValueReport converts the top-of-stack value into a report entry. A value
// marshalled to string counts as OK; a value marshalled to error (a gen.Err
// field pushed by the caller) counts as FAILED carrying the error text; any
// other value violates the string-or-error contract and counts as FAILED with
// an empty field value.
func buildValueReport(name string, top unifields.Unifielder) probeValueReport {
	var str string

	err := top.MarshalToStr(&str)
	if err == nil {
		return probeValueReport{
			FieldName:  name,
			FieldValue: str,
			Status:     probeStatusOK,
		}
	}

	var fieldErr error

	err = top.MarshalToError(&fieldErr)
	if err == nil {
		return probeValueReport{
			FieldName:  name,
			FieldValue: fieldErr.Error(),
			Status:     probeStatusFailed,
		}
	}

	return probeValueReport{
		FieldName:  name,
		FieldValue: "",
		Status:     probeStatusFailed,
	}
}
