package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"os"
)

var qualificationPath, qualificationDigest string

func reviewStandalone(args []string) error {
	if len(args) != 0 || examinationPath == "" || qualificationPath == "" || !observationwire.StandaloneDesignEnabled() {
		return errEnrollment
	}
	cfg, err := enrolledConfig(examinationPath)
	if err != nil || !cfg.Enabled || os.Getenv("SYSENG_ENABLE_NATIVE_DESIGN") != "1" || cfg.ProfileID != "installed-codex" || cfg.Examination == nil {
		return errEnrollment
	}
	data, err := enrolledQualification()
	if err != nil {
		return errEnrollment
	}
	ctx, cancel := signalContext()
	defer cancel()
	result, err := broker.ReviewStandaloneFinal(ctx, cfg, data, engineerCli.ReviewStandalone)
	if err == nil {
		fmt.Println(result)
	}
	return err
}

func enrolledQualification() ([]byte, error) {
	data, err := os.ReadFile(qualificationPath)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != qualificationDigest {
		return nil, errEnrollment
	}
	return data, nil
}
