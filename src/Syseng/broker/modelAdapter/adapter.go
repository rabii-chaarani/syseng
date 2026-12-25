package modeladapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/draftcontext"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const windowsSysMLSHA256 = "a91a577842370b08daf3f4fd3a1c76e5f59a7010399281bcffe2952dd5e233a6"
const pinnedSysMLSHA256 = "fd1619dd5f68586709e543d39d1f6cd7bbfcfdd6d38f1169325acf07e9d380fe"

type Adapter struct {
	needs                 *needsMapping
	SysML                 string
	Scope                 contracts.EvidenceScope
	SnapshotRoot          string
	ScenarioWorker        ScenarioWorker
	EarlySimulationRunner EarlySimulationRunner
	scenarios             *scenarioAdapterState
	earlyRuns             map[string]contracts.EarlySimulationRunnerStart
	earlyLaunchAttempts   map[string]struct{}
}

func (a Adapter) Run(ctx context.Context, port contracts.ModelEvidencePort) error {
	return (&a).run(ctx, port)
}

func (a *Adapter) run(ctx context.Context, port contracts.ModelEvidencePort) error {
	if a == nil {
		return errors.New("model adapter is required")
	}
	if ctx == nil {
		return errors.New("model adapter requires a context")
	}
	a.scenarios = newScenarioAdapterState()
	a.earlyRuns = make(map[string]contracts.EarlySimulationRunnerStart)
	a.earlyLaunchAttempts = make(map[string]struct{})
	selectionRequests := port.ResolveSelection
	exerciseModelRequests := port.ResolveExerciseModel
	selectionResults := port.ResolvedSelection
	if selectionRequests == nil || selectionResults == nil {
		selectionRequests = nil
	}
	if exerciseModelRequests == nil || selectionResults == nil {
		exerciseModelRequests = nil
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case call, ok := <-selectionRequests:
			if !ok {
				selectionRequests = nil
				if port.Request == nil && exerciseModelRequests == nil {
					return nil
				}
				continue
			}
			result := a.resolveSelection(ctx, call)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case selectionResults <- result:
			}
		case call, ok := <-exerciseModelRequests:
			if !ok {
				exerciseModelRequests = nil
				if port.Request == nil && selectionRequests == nil {
					return nil
				}
				continue
			}
			result := a.resolveExerciseModel(ctx, call)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case selectionResults <- result:
			}
		case call, ok := <-port.Request:
			if !ok {
				return nil
			}
			result := a.handle(ctx, call)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case port.Result <- result:
			}
		}
	}
}

func (a Adapter) resolveSelection(ctx context.Context, call *contracts.ModelSelectionResolutionCall) *contracts.ModelSelectionResolutionResult {
	result := &contracts.ModelSelectionResolutionResult{}
	if call == nil {
		result.Blocker = stringPointer("model selection call is required")
		return result
	}
	result.Exchange = call.Exchange
	blocked := func(message string) *contracts.ModelSelectionResolutionResult {
		result.Blocker = stringPointer(message)
		return result
	}
	if strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return blocked("model selection exchange is incomplete")
	}
	if strings.TrimSpace(a.Scope.ProjectId) == "" || strings.TrimSpace(a.Scope.SnapshotId) == "" {
		return blocked("model adapter scope is not configured")
	}
	if strings.TrimSpace(call.Caller.PrincipalId) == "" || strings.TrimSpace(call.Caller.ProjectId) == "" {
		return blocked("authenticated model selection caller is incomplete")
	}
	if call.Caller.Role != contractbase.CallerRoleAgent && call.Caller.Role != contractbase.CallerRoleEngineer {
		return blocked("authenticated model selection caller role is unsupported")
	}
	if call.Caller.ProjectId != a.Scope.ProjectId {
		return blocked("model selection caller project does not match the configured project")
	}
	if strings.TrimSpace(call.SnapshotKey) == "" {
		return blocked("model selection snapshot key is required")
	}
	if call.SnapshotKey != a.Scope.SnapshotId {
		return blocked("model selection snapshot does not match the configured snapshot")
	}
	root, err := a.snapshotRoot()
	if err != nil {
		return blocked(err.Error())
	}
	entryRel, err := canonicalModelEntry(root, call.ModelEntry)
	if a.missingReviewEntry(ctx, root, call, err) {
		result.ReadFailure = &contracts.ModelSelectionReadFailure{Scope: a.Scope, Reason: "Selected model entry is missing: " + call.ModelEntry}
		return result
	}
	if err != nil {
		return blocked(err.Error())
	}
	if _, err := modelSourceRoot(root, entryRel); err != nil {
		return blocked(err.Error())
	}
	return a.completeModelSelection(ctx, *call, root, filepath.ToSlash(entryRel), result)
}

func (a *Adapter) handle(ctx context.Context, call contracts.ModelEvidenceCall) (result contracts.ModelEvidenceResult) {
	var exchange *contracts.EvidenceExchange
	if call.Exchange != nil {
		value := *call.Exchange
		exchange = &value
	}
	defer func() {
		result.Exchange = exchange
		if call.Operation == contracts.ModelEvidenceOperationExercise && result.ScenarioExecutionStatus == "" {
			result.ScenarioExecutionStatus = contracts.ScenarioExecutionStatusUnestablished
		}
	}()

	if call.Scope != a.Scope {
		return blocked(call.Scope, "model evidence scope does not match the selected snapshot")
	}
	if a.Scope.ProjectId == "" || a.Scope.SnapshotId == "" {
		return blocked(call.Scope, "model adapter scope is not configured")
	}
	if call.RegisteredDraftValidation != nil {
		return a.registeredValidation(ctx, call)
	}
	if call.Scenario != nil && call.Operation != contracts.ModelEvidenceOperationExercise && call.Operation != contracts.ModelEvidenceOperationPrepareExercise {
		return blocked(call.Scope, "scenario input is only supported for exercise preparation or execution")
	}
	if len(call.Draft) > 0 && call.Operation != contracts.ModelEvidenceOperationValidate {
		return blocked(call.Scope, "draft files are only supported for validation operations")
	}

	return a.dispatchModelOperation(ctx, call)
}

func (a Adapter) load(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	root, err := a.snapshotRoot()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	_, entryRel, err := modelEntry(root, call.ModelEntry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	export, err := a.openModelAPI(ctx, root, entryRel)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	resolved, err := resolvedModel(export.elements)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	return contracts.ModelEvidenceResult{
		Scope:    call.Scope,
		Resolved: resolved,
	}
}

func (a Adapter) validate(ctx context.Context, call contracts.ModelEvidenceCall) (result contracts.ModelEvidenceResult) {
	result = contracts.ModelEvidenceResult{Scope: call.Scope}
	if len(call.Draft) > 0 {
		fingerprint := draftFingerprint(call.Draft)
		result.DraftFingerprint = &fingerprint
	}
	root, err := a.snapshotRoot()
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	_, entryRel, err := modelEntry(root, call.ModelEntry)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	sysml, err := a.pinnedSysML()
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	sources, err := modelSources(root, entryRel)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	sourceIndexes := make(map[string]int, len(sources))
	for index, source := range sources {
		rel, _ := filepath.Rel(root, source)
		sourceIndexes[filepath.Clean(rel)] = index
	}
	draftRoot := ""
	if len(call.Draft) > 0 {
		tempParent, err := tempParentOutsideSnapshot(root)
		if err != nil {
			result.Blocker = stringPointer(err.Error())
			return result
		}
		tempDir, err := os.MkdirTemp(tempParent, "syseng-model-adapter-draft-")
		if err != nil {
			result.Blocker = stringPointer(fmt.Sprintf("create draft directory: %v", err))
			return result
		}
		defer removeModelWorkspace(tempDir, &result)
		draftRoot = tempDir
		for index, source := range sources {
			rel, err := filepath.Rel(root, source)
			if err != nil {
				result.Blocker = stringPointer(fmt.Sprintf("stage selected model source: %v", err))
				return result
			}
			staged := filepath.Join(tempDir, rel)
			if err := os.MkdirAll(filepath.Dir(staged), 0o700); err != nil {
				result.Blocker = stringPointer(fmt.Sprintf("create staged model source path: %v", err))
				return result
			}
			contents, err := os.ReadFile(source)
			if err != nil {
				result.Blocker = stringPointer(fmt.Sprintf("read selected model source: %v", err))
				return result
			}
			if err := createStagedFile(staged, contents, 0o600); err != nil {
				if errors.Is(err, os.ErrExist) {
					result.Blocker = stringPointer("selected model sources contain duplicate staged destinations")
					return result
				}
				result.Blocker = stringPointer(fmt.Sprintf("stage selected model source: %v", err))
				return result
			}
			sources[index] = staged
		}
		seen := make(map[string]struct{}, len(call.Draft))
		for _, draft := range call.Draft {
			rel, err := cleanModelPath(draft.Path)
			if err != nil {
				result.Blocker = stringPointer(err.Error())
				return result
			}
			if _, exists := seen[rel]; exists {
				result.Blocker = stringPointer("draft contains duplicate model paths")
				return result
			}
			seen[rel] = struct{}{}
			staged := filepath.Join(tempDir, rel)
			if err := os.MkdirAll(filepath.Dir(staged), 0o700); err != nil {
				result.Blocker = stringPointer(fmt.Sprintf("create staged draft path: %v", err))
				return result
			}
			// UC14 supplies bytes only. A fresh directory cannot shadow a
			// pinned source, including on case-insensitive filesystems.
			if draftcontext.IsSubmission(ctx) {
				dir, err := os.MkdirTemp(tempDir, "submission-")
				if err != nil {
					result.Blocker = stringPointer(err.Error())
					return result
				}
				staged = filepath.Join(dir, filepath.Base(rel))
			}
			if index, exists := sourceIndexes[rel]; exists && !draftcontext.IsSubmission(ctx) {
				if err := os.WriteFile(staged, []byte(draft.Contents), 0o400); err != nil {
					result.Blocker = stringPointer(fmt.Sprintf("write staged draft: %v", err))
					return result
				}
				sources[index] = staged
			} else {
				if err := createStagedFile(staged, []byte(draft.Contents), 0o400); err != nil {
					if errors.Is(err, os.ErrExist) {
						result.Blocker = stringPointer("draft contains duplicate staged destination")
						return result
					}
					result.Blocker = stringPointer(fmt.Sprintf("write staged draft: %v", err))
					return result
				}
				sources = append(sources, staged)
			}
		}
	}
	sort.Strings(sources)
	args := []string{"-no-record-cache", "-validate", "-format", "json"}
	args = append(args, sources...)
	validationRoot := root
	if draftRoot != "" {
		validationRoot = draftRoot
	}
	stdout, stderr, runErr := runModelValidation(ctx, root, validationRoot, sysml, args...)
	if workerReportUnavailable(stdout, runErr) {
		result.Blocker = stringPointer(commandFailure("OpenSysML validation", stderr, runErr))
		return result
	}
	var report validationReport
	if err := json.Unmarshal(stdout, &report); err != nil {
		result.Blocker = stringPointer(commandFailure("OpenSysML validation report", stderr, err))
		return result
	}
	applyValidationReport(&result, report, root, draftRoot, stderr, runErr)
	if a.needs != nil && call.RegisteredDraftValidation != nil && (result.Diagnostics != nil || len(a.needs.sites) != 0) {
		if len(sources) != 1 || result.Blocker != nil || runErr != nil || report.Status != "holds" || !a.needs.attribute(call, report, sources[0], result.Diagnostics) {
			return blocked(call.Scope, errIncompleteDraft.Error())
		}
	}
	if result.Diagnostics != nil || result.Blocker != nil {
		return result
	}
	if call.RegisteredDraftValidation != nil {
		result.Diagnostics, err = architectureChecks(ctx, validationRoot, sysml, sources)
		if err != nil {
			result.Blocker = stringPointer(err.Error())
		}
	}
	return result
}

func applyValidationReport(result *contracts.ModelEvidenceResult, report validationReport, root, draftRoot string, stderr []byte, runErr error) {
	diagnostics := make(modelvalue.List[contracts.ModelDiagnostic], 0, len(report.Diagnostics))
	for _, diagnostic := range report.Diagnostics {
		var location *string
		if diagnostic.File != "" {
			value := diagnosticLocation(diagnostic.File, root, draftRoot, diagnostic.Line, diagnostic.Column)
			location = &value
		}
		diagnostics = append(diagnostics, contracts.ModelDiagnostic{
			Severity:       diagnostic.Severity,
			Text:           diagnostic.Message,
			SourceLocation: location,
		})
	}
	if len(diagnostics) > 0 {
		result.Diagnostics = &contracts.ModelDiagnostics{Entries: diagnostics}
		for _, d := range diagnostics {
			switch strings.ToLower(strings.TrimSpace(d.Severity)) {
			case "error", "fatal", "violation":
				return
			}
		}
	}
	if runErr != nil || report.Status != "holds" {
		result.Blocker = stringPointer(commandFailure("OpenSysML validation", stderr, runErr))
		if runErr == nil {
			result.Blocker = stringPointer("OpenSysML could not validate the selected model")
		}
	}
}

func tempParentOutsideSnapshot(root string) (string, error) {
	parent, err := filepath.Abs(os.TempDir())
	if err != nil {
		return "", fmt.Errorf("resolve temporary directory parent: %w", err)
	}
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		return "", fmt.Errorf("resolve temporary directory parent: %w", err)
	}
	info, err := os.Stat(parent)
	if err != nil || !info.IsDir() {
		if err == nil {
			err = errors.New("path is not a directory")
		}
		return "", fmt.Errorf("temporary directory parent is unavailable: %w", err)
	}
	rootInfo, err := os.Stat(root)
	if err != nil || !rootInfo.IsDir() {
		if err == nil {
			err = errors.New("path is not a directory")
		}
		return "", fmt.Errorf("selected snapshot is unavailable: %w", err)
	}
	for ancestor := parent; ; ancestor = filepath.Dir(ancestor) {
		ancestorInfo, err := os.Stat(ancestor)
		if err != nil {
			return "", fmt.Errorf("temporary directory parent is unavailable: %w", err)
		}
		if os.SameFile(rootInfo, ancestorInfo) {
			return "", errors.New("temporary directory parent is inside the selected snapshot")
		}
		if filepath.Dir(ancestor) == ancestor {
			break
		}
	}
	if parent == root || within(root, parent) {
		return "", errors.New("temporary directory parent is inside the selected snapshot")
	}
	return parent, nil
}

func createStagedFile(path string, contents []byte, mode fs.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := file.Write(contents); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func modelSourceRoot(root, entryRel string) (string, error) {
	modelRoot := filepath.Dir(filepath.Join(root, entryRel))
	if !within(root, modelRoot) {
		return "", errors.New("model source root must be inside the selected snapshot")
	}
	return modelRoot, nil
}

func modelSources(root, entryRel string) ([]string, error) {
	modelRoot, err := modelSourceRoot(root, entryRel)
	if err != nil {
		return nil, err
	}
	var sources []string
	err = filepath.WalkDir(modelRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("read selected model source tree: %w", walkErr)
		}
		if entry.IsDir() || entry.Type()&fs.ModeSymlink != 0 || !strings.EqualFold(filepath.Ext(entry.Name()), ".sysml") {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("inspect selected model source: %w", err)
		}
		if info.Mode().IsRegular() {
			sources = append(sources, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(sources) == 0 {
		return nil, errors.New("selected model source tree contains no SysML files")
	}
	sort.Strings(sources)
	return sources, nil
}

func resolvedModel(elements []apiElement) (*contracts.ResolvedSysMLModel, error) {
	resolved := &contracts.ResolvedSysMLModel{
		RootNamespaces:       make(modelvalue.List[contracts.NamespaceReference], 0),
		DependencyCandidates: make(modelvalue.List[contracts.DependencyReference], 0),
		TextAnnotations:      make(modelvalue.List[contracts.ResolvedTextAnnotation], 0),
	}
	qualifiedNames := make(map[string]string)
	elementsByID := make(map[string]apiElement)
	var documentation []apiElement
	for _, element := range elements {
		if element.ID != "" && element.QualifiedName != "" {
			qualifiedNames[element.ID] = element.QualifiedName
		}
		if element.ID != "" {
			elementsByID[element.ID] = element
		}
		switch element.Type {
		case "Namespace":
			if element.ID != "" && element.Owner.ID == "" {
				resolved.RootNamespaces = append(resolved.RootNamespaces, contracts.NamespaceReference{ID: element.ID})
			}
		case "Dependency":
			if element.ID == "" {
				return nil, errors.New("OpenSysML dependency evidence had no identifier")
			}
			resolved.DependencyCandidates = append(resolved.DependencyCandidates, contracts.DependencyReference{ID: element.ID})
		case "Documentation":
			documentation = append(documentation, element)
		case "sysx:Note":
			// OpenSysML notes expose no annotated element, only their own ID.
			if element.ID == "" || element.NoteText == nil {
				return nil, errors.New("OpenSysML text note evidence was incomplete")
			}
			resolved.TextAnnotations = append(resolved.TextAnnotations, contracts.ResolvedTextAnnotation{
				SourceElement: element.ID, MetadataDefinition: "sysx:Note", FieldName: "sysx:noteText", TextValue: *element.NoteText,
			})
		}
	}
	if len(resolved.RootNamespaces) == 0 && len(elements) > 0 {
		return nil, errors.New("OpenSysML resolved export contained no root namespaces")
	}
	for _, element := range documentation {
		if element.Body == nil || element.DocumentedElement.ID == "" {
			return nil, errors.New("OpenSysML documentation evidence was incomplete")
		}
		sourceElement := qualifiedNames[element.DocumentedElement.ID]
		if sourceElement == "" {
			return nil, errors.New("OpenSysML documentation target was not named in the resolved export")
		}
		resolved.TextAnnotations = append(resolved.TextAnnotations, contracts.ResolvedTextAnnotation{
			SourceElement: sourceElement, MetadataDefinition: "KerML::Documentation", FieldName: "body", TextValue: *element.Body,
		})
	}
	fieldsByOwner := make(map[string][]apiElement)
	for _, element := range elements {
		if element.Type != "ReferenceUsage" || element.Name == "" || element.Owner.ID == "" {
			continue
		}
		fieldsByOwner[element.Owner.ID] = append(fieldsByOwner[element.Owner.ID], element)
	}
	for _, usage := range elements {
		if usage.Type != "MetadataUsage" {
			continue
		}
		for _, field := range fieldsByOwner[usage.ID] {
			var valueReference apiReference
			if json.Unmarshal(field.Value, &valueReference) != nil || valueReference.ID == "" {
				continue
			}
			valueElement := elementsByID[valueReference.ID]
			if valueElement.Type != "LiteralString" {
				continue
			}
			var textValue string
			if json.Unmarshal(valueElement.Value, &textValue) != nil {
				continue
			}
			metadataDefinition := qualifiedNames[usage.MetadataDefinition.ID]
			var targets []apiReference
			if json.Unmarshal(usage.AnnotatedElement, &targets) != nil || metadataDefinition == "" || len(targets) == 0 {
				return nil, errors.New("OpenSysML text metadata evidence was incomplete")
			}
			for _, target := range targets {
				sourceElement := qualifiedNames[target.ID]
				if sourceElement == "" {
					return nil, errors.New("OpenSysML text metadata target was not named in the resolved export")
				}
				resolved.TextAnnotations = append(resolved.TextAnnotations, contracts.ResolvedTextAnnotation{
					SourceElement: sourceElement, MetadataDefinition: metadataDefinition, FieldName: field.Name, TextValue: textValue,
				})
			}
		}
	}
	return resolved, nil
}

func (a Adapter) snapshotRoot() (string, error) {
	if a.SnapshotRoot == "" {
		return "", errors.New("snapshot root is not configured")
	}
	root, err := filepath.Abs(a.SnapshotRoot)
	if err != nil {
		return "", fmt.Errorf("resolve snapshot root: %w", err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve snapshot root: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		if err == nil {
			err = errors.New("path is not a directory")
		}
		return "", fmt.Errorf("snapshot root is unavailable: %w", err)
	}
	return root, nil
}

func modelEntry(root, value string) (string, string, error) {
	rel, err := cleanModelPath(value)
	if err != nil {
		return "", "", err
	}
	path := filepath.Join(root, rel)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", fmt.Errorf("model entry is unavailable: %w", err)
	}
	if resolved != path || !within(root, resolved) {
		return "", "", errors.New("model entry must resolve directly inside the selected snapshot")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		if err == nil {
			err = errors.New("path is not a regular file")
		}
		return "", "", fmt.Errorf("model entry is unavailable: %w", err)
	}
	return resolved, rel, nil
}

func canonicalModelEntry(root, value string) (string, error) {
	rel, err := cleanModelPath(value)
	if err != nil {
		return "", err
	}
	parts := strings.Split(rel, string(filepath.Separator))
	dir := root
	for i, part := range parts {
		name, err := storedModelPathName(dir, part)
		if err != nil {
			return "", err
		}
		parts[i] = name
		dir = filepath.Join(dir, name)
	}
	_, canonical, err := modelEntry(root, filepath.ToSlash(filepath.Join(parts...)))
	return canonical, err
}

func storedModelPathName(dir, name string) (string, error) {
	info, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		return "", fmt.Errorf("model entry is unavailable: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("model entry must resolve directly inside the selected snapshot")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read selected model source directory: %w", err)
	}
	for _, entry := range entries {
		if entry.Name() == name {
			return name, nil
		}
	}
	var match string
	for _, entry := range entries {
		if !strings.EqualFold(entry.Name(), name) {
			continue
		}
		stored, err := entry.Info()
		if err != nil {
			return "", fmt.Errorf("inspect selected model source: %w", err)
		}
		if os.SameFile(info, stored) {
			if match != "" {
				return "", errors.New("model entry path has ambiguous stored spelling")
			}
			match = entry.Name()
		}
	}
	if match == "" {
		return "", errors.New("model entry path has no matching stored spelling")
	}
	return match, nil
}

func cleanModelPath(value string) (string, error) {
	if value == "" || strings.Contains(value, "\\") || filepath.IsAbs(filepath.FromSlash(value)) || filepath.VolumeName(value) != "" {
		return "", errors.New("model paths must be non-empty project-relative paths")
	}
	rel := filepath.Clean(filepath.FromSlash(value))
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("model paths must stay inside the selected snapshot")
	}
	if !strings.EqualFold(filepath.Ext(rel), ".sysml") {
		return "", errors.New("only SysML source paths are supported")
	}
	return rel, nil
}

func (a Adapter) pinnedSysML() (string, error) {
	if err := workerAvailability(); err != nil {
		return "", err
	}
	if a.SysML == "" {
		return "", errors.New("pinned OpenSysML executable is not configured")
	}
	executable, err := exec.LookPath(a.SysML)
	if err != nil {
		return "", fmt.Errorf("find pinned OpenSysML executable: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return "", fmt.Errorf("resolve pinned OpenSysML executable: %w", err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return "", fmt.Errorf("resolve pinned OpenSysML executable: %w", err)
	}
	file, err := os.Open(executable)
	if err != nil {
		return "", fmt.Errorf("open pinned OpenSysML executable: %w", err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("verify pinned OpenSysML executable: %w", err)
	}
	expected := pinnedSysMLSHA256
	if windowsWorker {
		expected = windowsSysMLSHA256
	}
	// The portable verification worker uses the Linux release from setup-codex-cloud.sh.
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		expected = "5306c9fc65b8491f428daa1a2e0d38c5a276cbe11bb10bdb2169b8b5ef2d8a60"
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != expected {
		return "", fmt.Errorf("OpenSysML executable does not match the approved 0.13.0 pin")
	}
	return executable, nil
}

func draftFingerprint(draft modelvalue.List[contracts.SourceFile]) string {
	data, _ := json.Marshal(draft)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func commandFailure(operation string, stderr []byte, err error) string {
	detail := strings.TrimSpace(string(stderr))
	if err != nil && (detail == "" || isWorkerInfrastructureError(err)) {
		detail = err.Error()
	}
	if detail == "" {
		return operation + " failed"
	}
	return operation + " failed: " + detail
}

func diagnosticLocation(file, root, draftRoot string, line, column int) string {
	path := file
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	if absolute, err := filepath.Abs(path); err == nil {
		mapped := false
		if draftRoot != "" {
			if relative, ok := relativeTo(draftRoot, absolute); ok {
				path = filepath.ToSlash(relative)
				mapped = true
			}
		}
		if !mapped {
			if relative, ok := relativeTo(root, absolute); ok {
				path = filepath.ToSlash(relative)
			} else {
				path = absolute
			}
		}
	}
	if line > 0 {
		path += fmt.Sprintf(":%d", line)
		if column > 0 {
			path += fmt.Sprintf(":%d", column)
		}
	}
	return path
}

func relativeTo(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}

func within(root, path string) bool {
	_, ok := relativeTo(root, path)
	return ok
}

func blocked(scope contracts.EvidenceScope, message string) contracts.ModelEvidenceResult {
	return contracts.ModelEvidenceResult{Scope: scope, Blocker: &message}
}

func stringPointer(value string) *string { return &value }
