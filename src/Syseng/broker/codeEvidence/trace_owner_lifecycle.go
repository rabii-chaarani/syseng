package codeevidence

import (
	"context"
	"fmt"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func runTraceLifecycle(ctx context.Context, selection string, endpoints []codecontracts.TraceEndpoint, candidates modelvalue.List[brokercontracts.RealisationEvidence]) (codecontracts.TraceReply, error) {
	selectionValue, err := modelvalue.FromGo(selection)
	if err != nil {
		return codecontracts.TraceReply{}, fmt.Errorf("bind UC09 selection: %w", err)
	}
	endpointValues, err := modelvalue.FromGo(modelvalue.List[codecontracts.TraceEndpoint](endpoints))
	if err != nil {
		return codecontracts.TraceReply{}, fmt.Errorf("bind UC09 resolved endpoints: %w", err)
	}
	candidateValues, err := modelvalue.FromGo(candidates)
	if err != nil {
		return codecontracts.TraceReply{}, fmt.Errorf("bind UC09 correspondence evidence: %w", err)
	}
	invocation, err := NewTraceInvocation(modelvalue.Slots{
		"submittedSelection":  selectionValue,
		"submittedEndpoints":  endpointValues,
		"submittedCandidates": candidateValues,
	}, nil)
	if err != nil {
		return codecontracts.TraceReply{}, fmt.Errorf("create UC09 lifecycle: %w", err)
	}
	snapshot, err := invocation.Start(ctx)
	if err != nil {
		return codecontracts.TraceReply{}, fmt.Errorf("run UC09 lifecycle: %w", err)
	}
	if snapshot.State != "answered" {
		return codecontracts.TraceReply{}, fmt.Errorf("UC09 lifecycle ended in unexpected state %q", snapshot.State)
	}
	value := snapshot.Slots["retainedReply"]
	if value == nil {
		return codecontracts.TraceReply{}, fmt.Errorf("UC09 lifecycle returned no retained reply")
	}
	reply, err := modelvalue.ToGo[codecontracts.TraceReply](value, nil)
	if err != nil {
		return codecontracts.TraceReply{}, fmt.Errorf("read UC09 lifecycle reply: %w", err)
	}
	return reply, nil
}
