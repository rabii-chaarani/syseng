package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func retainUC14Examination(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, examined brokercontracts.Examination) error {
	if port.RecordUpdate == nil || port.CommitReceipt == nil {
		return errors.New("UC14 protected examination record port is unavailable")
	}
	record := &brokercontracts.RetainedExamination{
		ExaminationId: dispatch.InvocationId,
		Caller:        dispatch.Caller,
		Examined:      examined,
	}
	update := &brokercontracts.ProjectRecordUpdate{Caller: dispatch.Caller, Examination: record}
	if err := sendUC14Value(ctx, port.RecordUpdate, update, "protected record update"); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case receipt, open := <-port.CommitReceipt:
		if !open {
			return errors.New("UC14 protected record commit receipt channel is closed")
		}
		if receipt == nil || !receipt.Committed {
			return errors.New("UC14 examination record was not committed")
		}
	}
	return nil
}

func stageUC14Blocker(ctx context.Context, port brokercontracts.WorkflowDispatchPort, scope brokercontracts.EvidenceScope, requestedScope *string, blocker string) error {
	if strings.TrimSpace(blocker) == "" {
		blocker = "Repository evidence was unavailable. Provide access to the requested snapshot and scope."
	}
	reply := contracts.ExaminationReply{
		SnapshotId:    stringPointer(scope.SnapshotId),
		Scope:         uc14ReplyScope(requestedScope, ""),
		Gaps:          modelvalue.List[string]{blocker},
		Clarification: modelvalue.List[string]{blocker},
	}
	if err := sendUC14Value(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "staged result"); err != nil {
		return fmt.Errorf("stage UC14 blocked examination reply: %w", err)
	}
	return nil
}

func qualifyUC14Citations(examined brokercontracts.Examination, citations modelvalue.List[string], gaps *modelvalue.List[string]) modelvalue.List[string] {
	prefix := strings.TrimSpace(examined.SnapshotId) + ":"
	// A qualified element is bound by the trusted observer's exact scope
	// receipt. Its source and tests can live in different directories.
	if scope := strings.TrimSpace(examined.Scope); !strings.Contains(scope, "::") {
		prefix += scope + "/"
	}
	qualified := make(modelvalue.List[string], 0, len(citations))
	for _, citation := range citations {
		if uc14CitationMatches(citation, prefix) {
			qualified = append(qualified, citation)
			continue
		}
		*gaps = appendUC14Gap(*gaps, "An evidence item lacked a source reference for the requested snapshot and scope; provide a qualified source citation.")
	}
	return qualified
}

func uc14CitationMatches(citation, prefix string) bool {
	citation = strings.TrimSpace(citation)
	if prefix == "" || !strings.HasPrefix(citation, prefix) {
		return false
	}
	remainder := strings.TrimPrefix(citation, prefix)
	separator := strings.IndexAny(remainder, " \t\r\n")
	if separator <= 0 || strings.TrimSpace(remainder[separator:]) == "" {
		return false
	}
	reference := remainder[:separator]
	colon := strings.LastIndex(reference, ":")
	if colon <= 0 || colon == len(reference)-1 {
		return false
	}
	path, line := reference[:colon], reference[colon+1:]
	if strings.Contains(path, "\\") || strings.Contains(path, ":") || strings.HasPrefix(path, "/") || !uc14LineReference(line) {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func uc14LineReference(line string) bool {
	parts := strings.Split(line, "-")
	if len(parts) == 0 || len(parts) > 2 {
		return false
	}
	first, err := strconv.Atoi(parts[0])
	if err != nil || first <= 0 {
		return false
	}
	if len(parts) == 1 {
		return true
	}
	last, err := strconv.Atoi(parts[1])
	return err == nil && last >= first
}

func uc14ReplyScope(requested *string, observed string) *string {
	if requested != nil && strings.TrimSpace(*requested) != "" {
		return stringPointer(strings.TrimSpace(*requested))
	}
	if strings.TrimSpace(observed) == "" {
		return nil
	}
	return stringPointer(strings.TrimSpace(observed))
}

func qualifyExamination(result *brokercontracts.RepositoryEvidenceResult, scope brokercontracts.EvidenceScope, request contracts.ExamineCodebase) (brokercontracts.Examination, string) {
	examined := *result.Examination
	examined.CitedEvidence = slices.Clone(examined.CitedEvidence)
	examined.Gaps = slices.Clone(examined.Gaps)
	for _, gap := range result.Gaps {
		if gap = strings.TrimSpace(gap); gap != "" {
			examined.Gaps = appendUC14Gap(examined.Gaps, gap)
		}
	}
	if examined.SnapshotId != scope.SnapshotId {
		examined.Accessible = false
		examined.CitedEvidence = nil
		examined.SnapshotId = scope.SnapshotId
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence did not resolve to the requested snapshot; provide evidence from that snapshot.")
	}
	requestedScope := ""
	if request.Scope != nil {
		requestedScope = strings.TrimSpace(*request.Scope)
	}
	if requestedScope != "" && strings.TrimSpace(examined.Scope) != requestedScope {
		examined.ClearScope = false
		examined.CitedEvidence = nil
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence did not resolve to the requested scope; identify the intended code elements.")
	}
	if strings.TrimSpace(examined.Scope) == "" {
		examined.ClearScope = false
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence did not identify a clear modelling scope; identify the intended code elements.")
	}
	if examined.Accessible && (result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "") {
		examined.Accessible = false
		examined.CitedEvidence = nil
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence generation was unavailable; provide a readable snapshot and fresh source and test evidence.")
	}
	if examined.Accessible && examined.ClearScope {
		examined.CitedEvidence = qualifyUC14Citations(examined, examined.CitedEvidence, &examined.Gaps)
	}

	return examined, requestedScope
}
