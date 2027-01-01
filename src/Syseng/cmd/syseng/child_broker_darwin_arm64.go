//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func runBrokerChild(args []string) error {
	if len(args) != 0 {
		return errors.New("broker child does not accept command-line bootstrap data")
	}
	var config broker.NativeGoSourceConfig
	if err := readBootstrap(3, &config); err != nil {
		return err
	}
	if err := restoreExamination(&config); err != nil {
		return err
	}
	config.DraftRuleAnchor = installedDraftRuleAnchor()
	if observationwire.StandaloneDesignEnabled() {
		if examinationPath == "" || examinationDigest == "" || config.Examination == nil || config.DraftRuleAnchor != nil || config.ProfileID != "installed-codex" || !config.DesignEnabled {
			return errEnrollment
		}
		config.StandaloneReview = engineerCli.ReviewStandalone
		if os.Getenv("SYSENG_ENABLE_WORKSPACE") == "1" && qualificationPath != "" {
			data, err := enrolledQualification()
			if err != nil {
				return err
			}
			config.StandaloneQualification = data
		}
	}
	ready := os.NewFile(4, "syseng-broker-ready")
	if ready == nil {
		return errors.New("broker readiness descriptor is unavailable")
	}
	defer ready.Close()
	ctx, cancel := signalContext()
	defer cancel()
	err := broker.RunNativeGoSourceBroker(ctx, config, brokerReadyMarker(ready))
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func brokerReadyMarker(ready *os.File) func() error {
	var once sync.Once
	var result error
	return func() error {
		once.Do(func() {
			_, result = io.WriteString(ready, "ready\n")
			result = errors.Join(result, ready.Close())
		})
		return result
	}
}
