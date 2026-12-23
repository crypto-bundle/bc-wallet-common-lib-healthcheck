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
)

var (
	ErrProbeNotReady  = errors.New("probe unit is not ready")
	ErrProbeUnhealthy = errors.New("probe unit is unhealthy")
)

var _ probeStatesService = (*probeStatesUnit)(nil)

type probeStatesUnit struct {
	e             errorFormatterService
	mu            *sync.RWMutex
	states        map[string]*probeStatesList
	mustBeSuccess []string
	status        probeUnitStatus
}

func NewProbeStateUnit(
	errFmtSvc errorFormatterService,
	requiredStateFields ...string,
) *probeStatesUnit {
	statesMap := make(map[string]*probeStatesList, len(requiredStateFields))

	for _, name := range requiredStateFields {
		list := NewProbeStateList(defaultStatesListSize)

		list.AddState(&ProbeUnitResult{
			Name:       name,
			Value:      nil, // empty initial value
			err:        nil,
			isRequired: true,
		})

		statesMap[name] = list
	}

	return &probeStatesUnit{
		mu: &sync.RWMutex{},
		e:  errFmtSvc,

		status:        ProbeUnitStatusSuccess,
		mustBeSuccess: requiredStateFields,
		states:        statesMap,
	}
}

func (w *probeStatesUnit) GetStatus() *ProbeUnitStatusReport {
	w.mu.RLock()
	defer w.mu.RUnlock()

	states := w.getLatestStates()
	localStatus := w.computeStatusLocal(states)

	return &ProbeUnitStatusReport{
		Status: localStatus,
		States: states,
	}
}

func (w *probeStatesUnit) computeStatusLocal(states map[string]ProbeUnitResult) probeUnitStatus {
	for _, r := range states {
		if r.isRequired && r.err != nil {
			return ProbeUnitStatusFailed
		}
	}

	return ProbeUnitStatusSuccess
}

func (w *probeStatesUnit) GetState(name string) *ProbeUnitResult {
	w.mu.RLock()
	defer w.mu.RUnlock()

	value, ok := w.states[name]
	if !ok {
		return nil
	}

	return value.GetLastState()
}

func (w *probeStatesUnit) GetStatesByNames(names ...string) map[string]ProbeUnitResult {
	w.mu.RLock()
	defer w.mu.RUnlock()

	res := make(map[string]ProbeUnitResult, len(names))

	for _, v := range names {
		value, isExists := w.states[v]
		if !isExists {
			continue
		}

		last := value.GetLastState()
		if last == nil {
			continue
		}

		res[v] = last.Clone()
	}

	return res
}

func (w *probeStatesUnit) GetStates() map[string]ProbeUnitResult {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.getLatestStates()
}

func (w *probeStatesUnit) getLatestStates() map[string]ProbeUnitResult {
	res := make(map[string]ProbeUnitResult, len(w.states))

	for k, v := range w.states {
		last := v.GetLastState()
		if last != nil {
			res[k] = last.Clone()
		}
	}

	return res
}

func (w *probeStatesUnit) SetStateMessage(name string, message string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.setSnapshotWithUnifiedValueLocked(name, message, nil, false)
}

func (w *probeStatesUnit) SetStateValue(name string, value any) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.setSnapshotWithUnifiedValueLocked(name, value, nil, false)

	return nil
}

func (w *probeStatesUnit) SetStateError(name string, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	switch {
	case err != nil:
		isRequired := false
		if _, ok := w.states[name]; !ok {
			isRequired = true
		} else {
			for _, n := range w.mustBeSuccess {
				if n == name {
					isRequired = true

					break
				}
			}
		}

		w.setSnapshotWithUnifiedValueLocked(name, err.Error(), err, isRequired)

	case containsName(name, w.mustBeSuccess):
		if _, ok := w.states[name]; ok {
			w.setSnapshotWithUnifiedValueLocked(name, "", nil, false)
		}

	default:
	}
}

func (w *probeStatesUnit) setSnapshotWithUnifiedValueLocked(name string, val any, setErr error, isRequired bool) {
	valContainer, convErr := NewUnifiedValue(val)
	if convErr != nil {
		return
	}

	snapshot := &ProbeUnitResult{
		Name:       name,
		Value:      valContainer,
		err:        setErr,
		isRequired: isRequired,
	}

	stateList, ok := w.states[name]
	if !ok {
		stateList = NewProbeStateList(defaultStatesListSize)
		w.states[name] = stateList
	}

	stateList.AddState(snapshot)
	w.recalculateStatusLocked()
}

func (w *probeStatesUnit) GetHistory(name string) []*ProbeUnitResult {
	w.mu.RLock()
	defer w.mu.RUnlock()

	value, ok := w.states[name]
	if !ok {
		return nil
	}

	return value.GetAllStates()
}

func (w *probeStatesUnit) GetHistoryCount(name string) uint {
	w.mu.RLock()
	defer w.mu.RUnlock()

	value, ok := w.states[name]
	if !ok {
		return 0
	}

	return value.GetStatesCount()
}

func (w *probeStatesUnit) recalculateStatusLocked() {
	w.status = ProbeUnitStatusSuccess

	for _, r := range w.states {
		last := r.getLastStateLocked()
		if last == nil {
			continue
		}

		if last.isRequired && last.err != nil {
			w.status = ProbeUnitStatusFailed

			return
		}
	}
}

func containsName(name string, items []string) bool {
	for _, v := range items {
		if v == name {
			return true
		}
	}

	return false
}
