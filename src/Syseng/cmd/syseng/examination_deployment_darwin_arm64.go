package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// The enrolled binary pins the full provisioning document. Requests and the
// child bootstrap cannot select an evidence index, project or policy.
var examinationPath, examinationDigest string
var errEnrollment = errors.New("unverified native examination deployment")

type examinationDeployment struct {
	Host  broker.NativeGoSourceConfig
	Index repo.ExaminationIndex
}

func enrolledConfig(path string) (broker.NativeGoSourceConfig, error) {
	var d examinationDeployment
	if examinationPath == "" && examinationDigest == "" {
		return loadNativeGoSourceConfig(path)
	}
	if path == "" || path != examinationPath {
		return d.Host, errEnrollment
	}
	data, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != examinationDigest {
		return d.Host, errEnrollment
	}
	if err := decodeOneJSON(bytes.NewReader(data), &d); err != nil {
		return d.Host, errEnrollment
	}
	if observationwire.NativeExaminationEnabled() {
		d.Host.Examination = &d.Index
	} else {
		d.Host.Enabled = false
	}
	return d.Host, nil
}

func restoreExamination(cfg *broker.NativeGoSourceConfig) error {
	if examinationPath == "" && examinationDigest == "" {
		return nil
	}
	pinned, err := enrolledConfig(examinationPath)
	if err != nil || cfg.HostPID != os.Getppid() || cfg.UID != uint32(os.Geteuid()) {
		return errEnrollment
	}
	pinned.SessionID, pinned.HostPID, pinned.AdapterPID, pinned.UID = cfg.SessionID, cfg.HostPID, cfg.AdapterPID, cfg.UID
	pinned.ObservationSocket, pinned.DispatchSocket = cfg.ObservationSocket, cfg.DispatchSocket
	pinned.DesignEnabled = os.Getenv("SYSENG_ENABLE_NATIVE_DESIGN") == "1"
	cfg.Examination = pinned.Examination
	if !reflect.DeepEqual(*cfg, pinned) {
		return errEnrollment
	}
	return nil
}
