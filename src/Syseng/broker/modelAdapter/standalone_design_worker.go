package modeladapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// ValidateStandaloneDesign validates supplied SysML bytes in a private workspace
// with the pinned OpenSysML worker. Source order is preserved for resolution.
func ValidateStandaloneDesign(ctx context.Context, sysml, scratch string, files []bc.SourceFile) ([]string, error) {
	return ValidateStandaloneStage(ctx, sysml, scratch, files, false)
}

// ValidateStandaloneStage checks the assembled architecture once it is in scope.
func ValidateStandaloneStage(ctx context.Context, sysml, scratch string, files []bc.SourceFile, architecture bool) ([]string, error) {
	if ctx == nil {
		return nil, errors.New("standalone design validation requires a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	paths, findings := standaloneDesignSourcePaths(files)
	if len(findings) > 0 {
		return findings, nil
	}
	if strings.TrimSpace(scratch) == "" {
		return nil, errors.New("standalone design scratch is required")
	}
	tool, err := (Adapter{SysML: sysml}).pinnedSysML()
	if err != nil {
		return nil, err
	}
	scratchRoot, err := filepath.Abs(scratch)
	if err != nil {
		return nil, err
	}
	return validateStandaloneDesignWorkspace(ctx, tool, scratchRoot, files, paths, architecture)
}

func validateStandaloneDesignWorkspace(ctx context.Context, tool, scratch string, files []bc.SourceFile, paths []string, architecture bool) (findings []string, err error) {
	return withStandaloneWorkspace(scratch, files, paths, func(workspace string, sources []string) ([]string, error) {
		return checkStandaloneSources(ctx, tool, workspace, sources, paths, architecture)
	})
}

func withStandaloneWorkspace(scratch string, files []bc.SourceFile, paths []string, check func(string, []string) ([]string, error)) (findings []string, err error) {
	workspace, err := os.MkdirTemp(scratch, "standalone-design-")
	if err != nil {
		return nil, fmt.Errorf("create standalone design workspace: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(workspace); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove standalone design workspace: %w", cleanupErr))
		}
	}()
	sources := make([]string, 0, len(files))
	for i, file := range files {
		source := filepath.Join(workspace, paths[i])
		if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
			return nil, fmt.Errorf("create standalone design source path: %w", err)
		}
		if err := createStagedFile(source, []byte(file.Contents), 0o400); err != nil {
			return nil, fmt.Errorf("write standalone design source: %w", err)
		}
		sources = append(sources, source)
	}
	return check(workspace, sources)
}

func checkStandaloneSources(ctx context.Context, tool, workspace string, sources, paths []string, architecture bool) (findings []string, err error) {
	args := append([]string{"-no-record-cache", "-validate", "-format", "json"}, sources...)
	output, stderr, runErr := runModelValidation(ctx, workspace, workspace, tool, args...)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if workerReportUnavailable(output, runErr) {
		return nil, errors.New(commandFailure("OpenSysML standalone design validation", stderr, runErr))
	}
	var report validationReport
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, errors.New(commandFailure("OpenSysML standalone design validation report", stderr, err))
	}
	if report.Status != "holds" && report.Status != "unresolved" {
		return nil, errors.New("OpenSysML returned a missing or invalid standalone validation status")
	}
	findings = standaloneDesignFindings(workspace, paths, report)
	if report.Status == "unresolved" {
		if len(findings) == 0 {
			return nil, errors.New("OpenSysML reported unresolved validation without an error diagnostic")
		}
		return findings, nil
	}
	if len(findings) > 0 {
		return findings, nil
	}
	if runErr != nil {
		return nil, errors.New(commandFailure("OpenSysML standalone design validation", stderr, runErr))
	}
	if !architecture {
		return []string{}, nil
	}
	diagnostics, err := architectureChecks(ctx, workspace, tool, sources)
	if err != nil {
		return nil, err
	}
	if diagnostics != nil {
		for _, finding := range diagnostics.Entries {
			findings = append(findings, finding.Text+": "+*finding.SourceLocation)
		}
	}
	return findings, nil
}
