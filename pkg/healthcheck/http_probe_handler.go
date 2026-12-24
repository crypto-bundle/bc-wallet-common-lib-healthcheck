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
	"log"
	"net/http"
	"sync"
)

var ErrProbeStatesUnitNil = errors.New("probe states unit is nil")

// httpHandler aggregates all registered probe states units and returns their combined
// health status as JSON.
type httpHandler struct {
	l   *log.Logger
	e   errorFormatterService
	cfg probeCheckerConfigService

	workers []probeStatesService
	mu      sync.RWMutex
}

// addStatesUnit appends a states unit to the handler. Units are polled in registration
// order when the report is built; a nil unit is rejected.
func (h *httpHandler) addStatesUnit(svc probeStatesService) error {
	if svc == nil {
		return h.e.Error(ErrProbeStatesUnitNil)
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.workers = append(h.workers, svc)

	return nil
}

// ServeHTTP writes the combined probe status response with HTTP 200 when the
// probe reports OK or HTTP 500 when any bucket of any registered unit is FAILED.
func (h *httpHandler) ServeHTTP(respWriter http.ResponseWriter, httpReq *http.Request) {
	h.mu.RLock()
	workers := h.workers
	h.mu.RUnlock()

	respData := &probeStatusReport{
		Status:    probeStatusOK,
		ProbeName: h.cfg.GetProbeName(),
		Data:      make(map[string]probeBucketReport),
	}

	for _, worker := range workers {
		unitReport := worker.GetStatus()
		if unitReport.Status == probeStatusFailed {
			respData.Status = probeStatusFailed
		}

		for bucketName, bucketReport := range unitReport.Data {
			respData.Data[bucketName] = bucketReport
		}
	}

	status := http.StatusOK

	if respData.Status == probeStatusFailed {
		status = http.StatusInternalServerError
	}

	respWriter.Header().Add("Content-Type", "application/json")
	respWriter.WriteHeader(status)

	if err := json.NewEncoder(respWriter).Encode(respData); err != nil {
		h.l.Printf("marshal response error: %v", err)
	}
}

// newHTTPHandler creates an httpHandler instance using the provided error
// formatter, logger and probe config. When errFmt is nil, the package-level
// default formatter defaultErrorsFmtSvc is used.
func newHTTPHandler(
	errFmt errorFormatterService,
	logger *log.Logger,
	configSvc probeCheckerConfigService,
) *httpHandler {
	if errFmt == nil {
		errFmt = defaultErrorsFmtSvc
	}

	return &httpHandler{
		l:   logger,
		e:   errFmt,
		cfg: configSvc,

		workers: make([]probeStatesService, 0),
		mu:      sync.RWMutex{},
	}
}
