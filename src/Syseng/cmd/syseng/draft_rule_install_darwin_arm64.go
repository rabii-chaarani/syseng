//go:build darwin && arm64

package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// These values are stamped by the protected deployment build, never its bootstrap.
var (
	draftRuleInstallRoot       string
	draftRuleInstallGeneration string
	draftRuleInstallDigest     string
	draftRuleInstallerUID      = "0"
	draftRuleProject           string
	draftRuleSnapshot          string
	draftRuleEntry             string
)

func installedDraftRuleAnchor() *projectrecords.DraftRuleAnchor {
	key, keyErr := base64.StdEncoding.DecodeString(draftRuleInstallRoot)
	generation, generationErr := strconv.ParseUint(draftRuleInstallGeneration, 10, 64)
	digest, digestErr := hex.DecodeString(draftRuleInstallDigest)
	if keyErr != nil || len(key) != ed25519.PublicKeySize || generationErr != nil || generation == 0 ||
		digestErr != nil || len(digest) != 32 || draftRuleProject == "" || draftRuleSnapshot == "" || draftRuleEntry == "" {
		return nil
	}
	return &projectrecords.DraftRuleAnchor{Root: key, Generation: generation, TransitionDigest: draftRuleInstallDigest,
		Project: draftRuleProject, Snapshot: draftRuleSnapshot, Entry: draftRuleEntry}
}

func runDraftRuleProvisionCommand(args []string) error {
	anchor := installedDraftRuleAnchor()
	uid, err := strconv.Atoi(draftRuleInstallerUID)
	if anchor == nil || err != nil || uid < 0 || os.Geteuid() != uid {
		return errors.New("draft rule provisioning requires the protected installer")
	}
	flags := flag.NewFlagSet("provision-draft-rules", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	records := flags.String("records", "", "absolute protected Records path")
	bundle := flags.String("package", "", "absolute signed installation package")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || !filepath.IsAbs(*records) || !filepath.IsAbs(*bundle) {
		return errors.New("expected exact Records path and signed installer package")
	}
	info, err := os.Lstat(*bundle)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("signed installer package must be a regular file")
	}
	data, err := os.ReadFile(*bundle)
	if err != nil {
		return err
	}
	ctx, cancel := signalContext()
	defer cancel()
	return broker.ProvisionNativeDraftRules(ctx, *records, *anchor, uid, data)
}
