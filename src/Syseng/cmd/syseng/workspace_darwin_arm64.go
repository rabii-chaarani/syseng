//go:build workspace && cgo

package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func workspaceEnrollment() (broker.NativeGoSourceConfig, string, error) {
	var none broker.NativeGoSourceConfig
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" || !observationwire.StandaloneDesignEnabled() || !filepath.IsAbs(examinationPath) || !filepath.IsAbs(qualificationPath) {
		return none, "", errEnrollment
	}
	cfg, err := enrolledConfig(examinationPath)
	if err != nil {
		return none, "", errEnrollment
	}
	data, err := os.ReadFile(qualificationPath)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != qualificationDigest {
		return none, "", errEnrollment
	}
	design, err := broker.WorkspaceDesign(cfg, data)
	if err != nil {
		return none, "", errEnrollment
	}
	cfg.StandaloneQualification = data
	return cfg, design, nil
}

func runWorkspace(args []string) error {
	if len(args) != 0 {
		return errEnrollment
	}
	ctx, cancel := signalContext()
	defer cancel()
	return launchWorkspace(ctx, engineerCli.ConfirmWorkspace, engineerCli.WorkspaceConsole, engineerCli.OpenWorkspaceLink)
}

func launchWorkspace(ctx context.Context, confirm func(context.Context, api.AuthenticatedCaller, string, *api.ReplaceApprovalPoints) error, console func() bool, open func(string) bool) error {
	cfg, design, err := workspaceEnrollment()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	engineer := api.AuthenticatedCaller{ProjectId: cfg.Caller.ProjectId, Role: api.CallerRoleEngineer, PrincipalId: "local-engineer"}
	if err := confirm(ctx, engineer, design, nil); err != nil {
		return err
	}
	store, err := broker.OpenWorkspaceRecords(ctx, cfg)
	if err != nil {
		return err
	}
	defer store.Close()
	reader := &dc.WorkspaceReader{Qualification: cfg.StandaloneQualification, Records: store, Author: cfg.Caller, Profile: cfg.ProfileID, DesignID: design, Resolve: (adapter.Adapter{SysML: cfg.SysMLExecutable}).ViewSources}
	owner := dc.WorkspaceReviews{Design: reader, Records: store}
	owner.Enrolled = func(c context.Context, who api.AuthenticatedCaller) bool {
		if c.Err() != nil || who != engineer || !console() {
			return false
		}
		_, _, err := workspaceEnrollment()
		return err == nil && store.WorkspacePermitted(c)
	}
	owner.Confirm = func(c context.Context, who api.AuthenticatedCaller, cmd api.ReplaceApprovalPoints) error {
		if who != engineer {
			return errEnrollment
		}
		return confirm(c, who, design, &cmd)
	}
	ready := make(chan string)
	done := make(chan error, 1)
	access := gateway.WorkspaceExamination{Author: cfg.Caller, SnapshotID: cfg.Examination.Scope.SnapshotId, Scope: cfg.Examination.Directory, Records: store}
	go func() {
		done <- syseng.ServeProjectWorkspace(ctx, new(gateway.OperationGateway), owner, engineer, nil, &access, ready)
	}()
	select {
	case err := <-done:
		return err
	case link := <-ready:
		if !owner.Enrolled(ctx, engineer) || !open(link) {
			cancel()
			return errors.Join(errors.New("could not open the authenticated workspace"), <-done)
		}
		return <-done
	}
}
