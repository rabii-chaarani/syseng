package codeevidence

import (
	"context"
	"errors"
	"slices"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const impactDeltaUnavailableGap = "change delta evidence unavailable"

// ImpactDeltaKind identifies the trusted basis for a normalized change delta.
type ImpactDeltaKind string

const (
	ImpactDeltaKindProposed  ImpactDeltaKind = "proposed"
	ImpactDeltaKindCompleted ImpactDeltaKind = "completed"
)

// ImpactDeltaRequest binds delta qualification to the admitted call and the
// exact repository evidence generation used by the pinned assessment.
// Providers must use typed, trusted proposal or comparison evidence. The
// optional free-text call description is not evidence of a delta or its kind.
type ImpactDeltaRequest struct {
	InvocationId    string
	Exchange        brokercontracts.EvidenceExchange
	Call            contracts.AssessChangeImpact
	Scope           brokercontracts.EvidenceScope
	GraphGeneration string
	Repository      brokercontracts.RepositoryEvidence
}

// ImpactDeltaReceipt carries normalized change evidence from a trusted
// provider. Completed evidence is valid only with an immutable base scope and
// its graph generation as well as the current head scope and generation.
type ImpactDeltaReceipt struct {
	Exchange            brokercontracts.EvidenceExchange
	Kind                ImpactDeltaKind
	Scope               brokercontracts.EvidenceScope
	GraphGeneration     string
	BaseScope           *brokercontracts.EvidenceScope
	BaseGraphGeneration *string
	Change              codecontracts.SubmittedChange
}

// ImpactDeltaProvider resolves proposed or completed delta evidence from a
// trusted source. The provider must return an error when the evidence is not
// bound to the request's exact scope, generation, and exchange.
type ImpactDeltaProvider interface {
	ResolveImpactDelta(context.Context, ImpactDeltaRequest) (ImpactDeltaReceipt, error)
}

func requestImpactRepositoryEvidence(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.AssessChangeImpact, scope brokercontracts.EvidenceScope) (brokercontracts.RepositoryEvidence, string, *brokercontracts.EvidenceExchange, []string, error) {
	gaps := []string{}
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return brokercontracts.RepositoryEvidence{}, "", nil, []string{"repository dependency evidence unavailable", impactDeltaUnavailableGap}, nil
	}
	call := &brokercontracts.RepositoryEvidenceCall{
		Scope: scope, UseCaseId: "UC12", Selection: slices.Clone(request.Targets),
	}
	if err := sendImpactValue(ctx, port.RepositoryRequest, call, "repository request"); err != nil {
		if ctx.Err() != nil {
			return brokercontracts.RepositoryEvidence{}, "", nil, nil, ctx.Err()
		}
		return brokercontracts.RepositoryEvidence{}, "", nil, []string{"repository dependency evidence unavailable", impactDeltaUnavailableGap}, nil
	}
	var result *brokercontracts.RepositoryEvidenceResult
	select {
	case <-ctx.Done():
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, ctx.Err()
	case received, open := <-port.RepositoryEvidence:
		if open {
			result = received
		}
	}
	if err := ctx.Err(); err != nil {
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, err
	}
	if result == nil {
		return brokercontracts.RepositoryEvidence{}, "", nil, []string{"repository dependency evidence unavailable", impactDeltaUnavailableGap}, nil
	}
	if result.Scope != scope {
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, errors.New("repository evidence scope does not match the admitted UC12 scope")
	}
	if !impactEvidenceExchangeMatches(dispatch.InvocationId, call.Exchange, result.Exchange) {
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, errors.New("repository evidence exchange does not match the UC12 assignment")
	}
	exchange := *call.Exchange
	if result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "" || result.Dependencies == nil {
		gaps = append(gaps, "repository dependency evidence unavailable", impactDeltaUnavailableGap)
		gaps = appendRepositoryProviderGaps(gaps, result.Gaps)
		return brokercontracts.RepositoryEvidence{}, "", &exchange, gaps, nil
	}
	gaps = appendRepositoryProviderGaps(gaps, result.Gaps)
	return *result.Dependencies, strings.TrimSpace(*result.GraphGeneration), &exchange, gaps, nil
}

func appendRepositoryProviderGaps(gaps []string, providerGaps modelvalue.List[string]) []string {
	for _, gap := range providerGaps {
		gap = strings.TrimSpace(gap)
		if gap != "" {
			gaps = appendImpactGap(gaps, "repository evidence gap: "+gap)
		}
	}
	return gaps
}

func impactEvidenceExchangeMatches(invocationID string, request, response *brokercontracts.EvidenceExchange) bool {
	return request != nil && response != nil && request.InvocationId == invocationID &&
		strings.TrimSpace(request.RequestId) != "" && *request == *response
}

func appendImpactGap(values []string, gap string) []string {
	gap = strings.TrimSpace(gap)
	if gap == "" || slices.Contains(values, gap) {
		return values
	}
	return append(values, gap)
}
