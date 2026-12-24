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
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"

	states "github.com/crypto-bundle/bc-wallet-common-lib-states/pkg/states"

	hc "github.com/crypto-bundle/bc-wallet-common-lib-healthcheck/pkg/healthcheck"
)

const (
	tickDatabaseInterval = 2 * time.Second
	tickCacheInterval    = 3 * time.Second
	tickAPIInterval      = 5 * time.Second
	unhealthyModulus     = 3

	livenessListenPort    = 8200
	readinessListenPort   = 8201
	startupListenPort     = 8202
	healthcheckListenPort = 8203
	pingListenPort        = 8204

	defaultHTTPReadTimeout  = 5 * time.Second
	defaultHTTPWriteTimeout = 10 * time.Second
)

var errDatabaseUnavailable = errors.New("database connection lost")

type mockErrFmt struct{}

func (mockErrFmt) ErrWithCode(err error, _ int) error             { return err }
func (mockErrFmt) NewErrorWithCode(_ string, _ int) error         { return nil }
func (mockErrFmt) ErrorGetCode(error) int                         { return 0 }
func (mockErrFmt) ErrGetCode(error) int                           { return 0 }
func (mockErrFmt) ErrorCodeIsOneOf(_ error, _ ...int) (int, bool) { return 0, false }
func (mockErrFmt) ErrCodeIsOneOf(_ error, _ ...int) (int, bool)   { return 0, false }
func (mockErrFmt) ErrorNoWrap(err error) error                    { return err }
func (mockErrFmt) ErrNoWrap(err error) error                      { return err }
func (mockErrFmt) ErrorOnly(err error, _ ...string) error         { return err }
func (mockErrFmt) Error(err error, _ ...string) error             { return err }
func (mockErrFmt) Errorf(err error, _ string, _ ...interface{}) error {
	return err
}
func (mockErrFmt) NewError(_ ...string) error                 { return nil }
func (mockErrFmt) NewErrorf(_ string, _ ...interface{}) error { return nil }

type statesPools struct {
	db    *states.StatesPool
	cache *states.StatesPool
	api   *states.StatesPool
}

func main() {
	logger := log.New(os.Stdout, "[demo] ", log.LstdFlags)
	errFmt := mockErrFmt{}

	ctx := context.Background()

	fatal := func(err error, message string) {
		if err != nil {
			logger.Fatalf("%s: %v", message, err)
		}
	}

	pools, err := newStatesPools()
	fatal(err, "unable to create states pools")

	registerPoolCallbacks(pools, logger)

	infraUnit := hc.NewProbeStatesUnit(errFmt)
	appUnit := hc.NewProbeStatesUnit(errFmt)

	fatal(infraUnit.RegisterStatesPool("db", pools.db),
		"unable to register db bucket")
	fatal(infraUnit.RegisterStatesPool("cache", pools.cache),
		"unable to register cache bucket")
	fatal(appUnit.RegisterStatesPool("api", pools.api),
		"unable to register api bucket")

	cfg := newProbesConfig()

	checker := hc.NewHTTPHealthChecker(errFmt, logger, cfg)

	fatal(checker.AddLivenessProbeChecker(cfg.LivenessProbeHTTPSrv, infraUnit, appUnit),
		"unable to register liveness probe")
	fatal(checker.AddRedinessProbeUnit(cfg.RedinessProbeHTTPSrv, infraUnit, appUnit),
		"unable to register readiness probe")
	fatal(checker.AddStartupProbeUnit(cfg.StartupProbeHTTPSrv, infraUnit),
		"unable to register startup probe")

	go func() {
		serveErr := checker.ListenAndServe(ctx)
		if serveErr != nil {
			logger.Printf("healthcheck stopped: %v", serveErr)
		}
	}()

	runStateLoop(pools, logger)
}

func newStatesPools() (*statesPools, error) {
	dbPool, err := states.NewStatesPool()
	if err != nil {
		return nil, fmt.Errorf("create db states pool: %w", err)
	}

	cachePool, err := states.NewStatesPool()
	if err != nil {
		return nil, fmt.Errorf("create cache states pool: %w", err)
	}

	apiPool, err := states.NewStatesPool()
	if err != nil {
		return nil, fmt.Errorf("create api states pool: %w", err)
	}

	return &statesPools{
		db:    dbPool,
		cache: cachePool,
		api:   apiPool,
	}, nil
}

func newProbesConfig() *hc.ProbesConfig {
	return &hc.ProbesConfig{
		LivenessProbeHTTPSrv: &hc.LivenessHTTPConfig{
			HealthCheckLivenessHTTPPath:         "/liveness",
			HealthCheckLivenessHTTPPort:         livenessListenPort,
			HealthCheckLivenessHTTPReadTimeout:  defaultHTTPReadTimeout,
			HealthCheckLivenessHTTPWriteTimeout: defaultHTTPWriteTimeout,
			HealthCheckLivenessEnabled:          true,
		},
		RedinessProbeHTTPSrv: &hc.ReadinessHTTPConfig{
			HealthCheckReadinessHTTPPath:         "/readiness",
			HealthCheckReadinessHTTPPort:         readinessListenPort,
			HealthCheckReadinessHTTPReadTimeout:  defaultHTTPReadTimeout,
			HealthCheckReadinessHTTPWriteTimeout: defaultHTTPWriteTimeout,
			HealthCheckReadinessEnabled:          true,
		},
		StartupProbeHTTPSrv: &hc.StartupHTTPConfig{
			HealthCheckStartupHTTPPath:         "/startup",
			HealthCheckStartupHTTPPort:         startupListenPort,
			HealthCheckStartupHTTPReadTimeout:  defaultHTTPReadTimeout,
			HealthCheckStartupHTTPWriteTimeout: defaultHTTPWriteTimeout,
			HealthCheckStartupEnabled:          true,
		},
		HealthcheckHTTPSrv: &hc.HealthcheckHTTPConfig{
			HealthcheckPath:         "/health",
			HealthcheckPort:         healthcheckListenPort,
			HealthcheckReadTimeout:  defaultHTTPReadTimeout,
			HealthcheckWriteTimeout: defaultHTTPWriteTimeout,
			HealthcheckEnabled:      true,
		},
		PingHTTPSrv: &hc.PingProbeHTTPConfig{
			PingProbeHTTPPath:         "/ping",
			PingProbeHTTPPort:         pingListenPort,
			PingProbeHTTPReadTimeout:  defaultHTTPReadTimeout,
			PingProbeHTTPWriteTimeout: defaultHTTPWriteTimeout,
			PingProbeEnabled:          true,
		},
	}
}

func registerPoolCallbacks(pools *statesPools, logger *log.Logger) {
	pools.db.RegisterCallback("db", newBucketCallback(logger, "db"))
	pools.cache.RegisterCallback("cache", newBucketCallback(logger, "cache"))
	pools.api.RegisterCallback("api", newBucketCallback(logger, "api"))
}

func newBucketCallback(logger *log.Logger, bucketName string) func(field unifields.Unifielder) error {
	return func(field unifields.Unifielder) error {
		var value string

		switch err := field.MarshalToStr(&value); {
		case err != nil:
			logger.Printf("bucket %q received a non-string state update", bucketName)
		default:
			logger.Printf("bucket %q updated: %s", bucketName, value)
		}

		return nil
	}
}

func runStateLoop(pools *statesPools, logger *log.Logger) {
	for {
		select {
		case <-time.After(tickDatabaseInterval):
			handleDBUpdate(pools.db, logger)
		case <-time.After(tickCacheInterval):
			handleCacheUpdate(pools.cache)
		case <-time.After(tickAPIInterval):
			handleAPIUpdate(pools.api)
		}
	}
}

func handleDBUpdate(pool *states.StatesPool, logger *log.Logger) {
	if time.Now().Unix()%unhealthyModulus == 0 {
		err := pool.Push("db", gen.Err(errDatabaseUnavailable))
		if err != nil {
			logger.Printf("unable to push db error state: %v", err)
		}

		return
	}

	err := pool.Push("db", gen.String("connected"))
	if err != nil {
		logger.Printf("unable to push db state: %v", err)
	}
}

func handleCacheUpdate(pool *states.StatesPool) {
	_ = pool.Push("cache", gen.String("operational"))
}

func handleAPIUpdate(pool *states.StatesPool) {
	_ = pool.Push("api", gen.String("healthy"))
}
