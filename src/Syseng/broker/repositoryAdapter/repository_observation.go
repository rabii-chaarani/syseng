package repositoryAdapter

import (
	"context"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func repositoryObservation(ctx context.Context, call contracts.RepositoryEvidenceCall, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)) contracts.RepositoryEvidenceResult {
	if strings.TrimSpace(call.Scope.ProjectId) == "" || strings.TrimSpace(call.Scope.SnapshotId) == "" {
		return repositoryCallGap(call, "requested repository scope is incomplete")
	}
	if call.Exchange != nil && (strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "") {
		return repositoryCallGap(call, "repository evidence exchange is incomplete")
	}
	if call.UseCaseId == goModuleUseCase || call.GoPackageDirectory != nil {
		if err := validateGoModuleRequest(call); err != nil {
			return repositoryCallGap(call, err.Error())
		}
	}
	if call.UseCaseId == traceUseCase {
		if err := validateTraceRequest(call); err != nil {
			return repositoryCallGap(call, err.Error())
		}
	}
	if call.UseCaseId != traceUseCase && (call.TraceSelection != nil || call.TraceLinks != nil) {
		return repositoryCallGap(call, "trace evidence requires UC09")
	}
	if call.UseCaseId == investigationUseCase && !validFeatureBinding(call) {
		return repositoryCallGap(call, "incomplete investigation binding")
	}
	if observe == nil {
		return repositoryCallGap(call, "repository evidence provider is unavailable")
	}
	call = cloneRepositoryEvidenceCall(call)
	request := cloneRepositoryEvidenceCall(call)
	observed, err := observe(ctx, repositoryProviderCall(request))
	if err != nil {
		return repositoryCallGap(call, "repository evidence observation failed")
	}
	if observed.Scope != call.Scope {
		return repositoryCallGap(call, "repository evidence scope does not match the request")
	}
	if !sameEvidenceExchange(call.Exchange, observed.Exchange) {
		return repositoryCallGap(call, "repository evidence exchange does not match the request")
	}
	observed.Exchange = cloneEvidenceExchange(call.Exchange)
	if call.UseCaseId == goModuleUseCase {
		return scopedGoModuleResult(call, observed)
	}
	if call.UseCaseId == traceUseCase {
		return scopedTraceObservation(call, observed)
	}
	return scopedGraphObservation(call, observed)
}

func cloneEvidenceExchange(exchange *contracts.EvidenceExchange) *contracts.EvidenceExchange {
	if exchange == nil {
		return nil
	}
	copy := *exchange
	return &copy
}

func cloneEvidenceString(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneEvidenceBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneTraceEvidenceBinding(binding contracts.TraceEvidenceBinding) contracts.TraceEvidenceBinding {
	binding.Graph.Generation = cloneEvidenceString(binding.Graph.Generation)
	binding.Graph.Unavailable = cloneEvidenceBool(binding.Graph.Unavailable)
	return binding
}

func cloneRepositoryEvidenceCall(call contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceCall {
	call.Exchange = cloneEvidenceExchange(call.Exchange)
	call.Selection = append(modelvalue.List[string](nil), call.Selection...)
	if call.RelatedModel != nil {
		model := *call.RelatedModel
		call.RelatedModel = &model
	}
	call.GoPackageDirectory = cloneEvidenceString(call.GoPackageDirectory)
	if call.TraceSelection != nil {
		binding := cloneTraceEvidenceBinding(*call.TraceSelection)
		call.TraceSelection = &binding
	}
	if call.TraceLinks != nil {
		links := *call.TraceLinks
		links.PinnedSelection = cloneTraceEvidenceBinding(links.PinnedSelection)
		call.TraceLinks = &links
	}
	return call
}

func sameEvidenceExchange(requested, observed *contracts.EvidenceExchange) bool {
	if requested == nil || observed == nil {
		return requested == nil && observed == nil
	}
	return *requested == *observed
}

func repositoryCallGap(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	result := repositoryGap(call.Scope, reason)
	result.Exchange = cloneEvidenceExchange(call.Exchange)
	return result
}
