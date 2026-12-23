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

package main

import (
	"log"
	"os"
	"time"

	hc "github.com/crypto-bundle/bc-wallet-common-lib-healthcheck/pkg/healthcheck"
)

const (
	tickDatabaseInterval = 2 * time.Second
	tickCacheInterval    = 3 * time.Second
	tickAPIInterval      = 5 * time.Second
	unhealthyModulus     = 3
	cacheHitRateVal      = 95.5
	nsecPerSec           = int64(1e9)
)

type mockErrFmt struct{}

func (mockErrFmt) ErrWithCode(err error, _ int) error            { return err }
func (mockErrFmt) NewErrorWithCode(text string, _ int) error     { return nil }
func (mockErrFmt) ErrorGetCode(error) int                         { return 0 }
func (mockErrFmt) ErrGetCode(error) int                           { return 0 }
func (mockErrFmt) ErrorCodeIsOneOf(_ error, codes ...int) (int, bool) { return 0, false }
func (mockErrFmt) ErrCodeIsOneOf(_ error, codes ...int) (int, bool)   { return 0, false }
func (mockErrFmt) ErrorNoWrap(err error) error                    { return err }
func (mockErrFmt) ErrNoWrap(err error) error                      { return err }
func (mockErrFmt) ErrorOnly(err error, _ ...string) error         { return err }
func (mockErrFmt) Error(err error, _ ...string) error             { return err }
func (mockErrFmt) Errorf(err error, format string, args ...interface{}) error {
	return err
}
func (mockErrFmt) NewError(_ ...string) error                 { return nil }
func (mockErrFmt) NewErrorf(_ string, _ ...interface{}) error { return nil }

func main() {
	logger := log.New(os.Stdout, "[demo] ", log.LstdFlags)
	errFmt := mockErrFmt{}

	dbState := hc.NewProbeStateUnit(errFmt, "db-primary", "db-replica")
	cacheState := hc.NewProbeStateUnit(errFmt, "redis-cluster", "memcached")
	apiState := hc.NewProbeStateUnit(errFmt, "api-gateway")

	for {
		select {
		case <-time.After(tickDatabaseInterval):
			handleDBUpdate(dbState, logger)
		case <-time.After(tickCacheInterval):
			handleCacheUpdate(cacheState)
		case <-time.After(tickAPIInterval):
			handleAPIUpdate(apiState)
		}
	}
}

func handleDBUpdate(state hc.ProbeStatesUnit, logger *log.Logger) {
	if time.Now().Unix()%unhealthyModulus == 0 {
		state.SetStateError("db-primary", hc.ErrProbeUnhealthy)

		return
	}

	lagMs := time.Now().Add(-50 * time.Millisecond).Sub(time.Now()).Milliseconds()
	if err := state.SetStateValue("replication-lag-ms", lagMs); err != nil {
		logger.Printf("warn: set replication-lag: %v", err)

		return
	}
	state.SetStateMessage("db-replica", "synced")
}

func handleCacheUpdate(state hc.ProbeStatesUnit) {
	if err := state.SetStateValue("cache-hit-rate", cacheHitRateVal); err != nil {
		return
	}
	state.SetStateMessage("memcached", "operational")
}

func handleAPIUpdate(state hc.ProbeStatesUnit) {
	ts := time.Now().UnixNano() / nsecPerSec
	if err := state.SetStateValue("requests-served", ts); err != nil {
		return
	}
	state.SetStateMessage("api-gateway", "healthy")
}
