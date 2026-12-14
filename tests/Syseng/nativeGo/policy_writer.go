//go:build darwin && arm64

// The native fixture uses this helper to exercise the trusted in-process writer.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "expected the fixture configuration and a policy change")
		os.Exit(2)
	}
	if err := updateFixturePolicy(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func updateFixturePolicy(path, action string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var cfg struct {
		RecordsPath string
		Policies    []projectrecords.CurrentAttemptPolicyConfig
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	if len(cfg.Policies) != 1 {
		return errors.New("fixture requires one policy")
	}
	ctx := context.Background()
	store, err := projectrecords.OpenPolicyStore(ctx, cfg.RecordsPath)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.InitializeCurrentPolicies(ctx, cfg.Policies); err != nil {
		return err
	}
	policy := cfg.Policies[0]
	switch action {
	case "deny":
		policy.PolicyRevision = "verified-current-deny"
		policy.StepPermits = false
		return store.UpdateCurrentPolicy(ctx, policy)
	case "revoke":
		return store.RevokeCurrentPolicy(ctx, policy.Caller, policy.Operation)
	default:
		return errors.New("unknown fixture policy change")
	}
}
