package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestExaminationEnrollmentBindsProjectAndCaller(t *testing.T) {
	oldPath, oldPin := examinationPath, examinationDigest
	defer func() { examinationPath, examinationDigest = oldPath, oldPin }()
	path := filepath.Join(t.TempDir(), "project.json")
	data := []byte(`{"Host":{"Enabled":true,"Caller":{"projectId":"test","principalId":"agent","role":"agent"}},"Index":{"Directory":"src"}}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	examinationPath = path
	examinationDigest = fmt.Sprintf("%x", sha256.Sum256(data))
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "0")
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	t.Setenv("SYSENG_ENABLE_NATIVE_UC14", "0")
	cfg, err := enrolledConfig(path)
	if err != nil || cfg.Enabled || cfg.Examination != nil {
		t.Fatal("disabled enrollment reachable")
	}
	t.Setenv("SYSENG_ENABLE_NATIVE_UC14", "1")
	cfg, err = enrolledConfig(path)
	if err != nil || cfg.Examination == nil {
		t.Fatal("enrollment missing")
	}
	cfg.HostPID = os.Getppid()
	cfg.UID = uint32(os.Geteuid())
	if err = restoreExamination(&cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Caller.PrincipalId = "other"
	if restoreExamination(&cfg) == nil {
		t.Fatal("different caller accepted")
	}
	if _, err = enrolledConfig(path + ".copy"); err == nil {
		t.Fatal("alternate deployment path accepted")
	}
	if err = os.WriteFile(path, append(data, ' '), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = enrolledConfig(path); err == nil {
		t.Fatal("changed deployment accepted")
	}
}
