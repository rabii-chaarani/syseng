//go:build workspace

package broker

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func WorkspaceDesign(cfg NativeGoSourceConfig, qualification []byte) (string, error) {
	var q st.Qualification
	if !cfg.Enabled || cfg.ProfileID != "installed-codex" || cfg.Examination == nil || !cfg.Examination.Standalone || cfg.Examination.Scope.SnapshotId == "" ||
		validateNativeSourcePolicies(cfg) != nil || !nativeSourceExecutable(cfg.SysMLExecutable) || !filepath.IsAbs(cfg.RecordsPath) ||
		json.Unmarshal(qualification, &q) != nil || q.Design == "" || strings.TrimSpace(q.Design) != q.Design {
		return "", errNeedsUnavailable
	}
	count := 0
	for _, p := range cfg.Policies {
		if p.Operation == observationwire.DesignOperation && p.Workflow == "NativeDesign" && p.Step == "Design" {
			count++
		}
	}
	if count != 1 || len(cfg.Policies) != 3 {
		return "", errNeedsUnavailable
	}
	return q.Design, nil
}

func OpenWorkspaceRecords(ctx context.Context, cfg NativeGoSourceConfig) (*pr.PolicyStore, error) {
	path, err := nativeSourceRecordsPath(cfg.RecordsPath)
	if err != nil {
		return nil, err
	}
	return pr.OpenWorkspaceRecords(ctx, path, cfg.Policies)
}
