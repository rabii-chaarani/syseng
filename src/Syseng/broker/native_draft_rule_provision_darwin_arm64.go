//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

// ProvisionNativeDraftRules is the protected installation entry, never a broker tool.
func ProvisionNativeDraftRules(ctx context.Context, recordsPath string, anchor projectrecords.DraftRuleAnchor,
	installerUID int, signed []byte) error {
	if os.Geteuid() != installerUID {
		return errors.New("draft rule provisioning requires the protected installer")
	}
	if !filepath.IsAbs(recordsPath) || filepath.Clean(recordsPath) != recordsPath {
		return errors.New("protected deployment requires a canonical Records path")
	}
	canonical, err := nativeSourceRecordsPath(recordsPath)
	if err != nil {
		return err
	}
	if canonical != recordsPath {
		return errors.New("protected deployment Records path crosses a symbolic link")
	}
	return projectrecords.ProvisionDraftRuleState(ctx, recordsPath, anchor, signed)
}

func reportNativeDraftRuleAuthority(ctx context.Context, cfg NativeGoSourceConfig, store *projectrecords.PolicyStore,
	reader *repositoryadapter.ImmutableGitReader) {
	anchor := cfg.DraftRuleAnchor
	if anchor == nil {
		return
	}
	status := "unavailable"
	if cfg.Caller.ProjectId == anchor.Project && strings.EqualFold(filepath.Ext(anchor.Entry), ".sysml") {
		status = store.DraftRuleAuthorityStatus(ctx, cfg.RecordsPath, *anchor)
	}
	if status == "current" {
		scope := brokercontracts.EvidenceScope{ProjectId: anchor.Project, SnapshotId: anchor.Snapshot}
		if _, err := reader.ReadFile(ctx, scope, anchor.Entry); err != nil {
			status = "unavailable"
		}
	}
	_ = json.NewEncoder(os.Stderr).Encode(map[string]string{"sysengNativeDraftAuthority": status})
}
