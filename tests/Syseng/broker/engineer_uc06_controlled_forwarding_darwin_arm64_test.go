//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestDarwinSelectedEngineerUC06IsForwarded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	connections := broker.NewConnections()
	modelSelectionCalls := make(chan *brokercontracts.ModelSelectionResolutionCall, 64)
	modelCalls := make(chan brokercontracts.ModelEvidenceCall, 64)
	repositorySelectionCalls := make(chan *brokercontracts.RepositorySelectionResolutionCall, 64)
	repositoryCalls := make(chan brokercontracts.RepositoryEvidenceCall, 64)
	cancelModelRequestSeen := make(chan struct{}, 1)
	releaseCanceledModel := make(chan struct{})
	modelRunner := func(providerCtx context.Context, port brokercontracts.ModelEvidencePort) error {
		select {
		case <-providerCtx.Done():
			return providerCtx.Err()
		case call, ok := <-port.ResolveSelection:
			if !ok {
				return nil
			}
			modelSelectionCalls <- call
			if call.SnapshotKey == "abandoned-model" {
				return nil
			}
			project, entry := call.Caller.ProjectId, call.ModelEntry
			if call.SnapshotKey == "foreign-model-key" {
				project = "project-b"
			}
			if call.SnapshotKey == "canonical-model-key" {
				entry = "model/system_model.sysml"
			}
			bound := brokercontracts.BoundModelSelection{Scope: brokercontracts.EvidenceScope{ProjectId: project, SnapshotId: "model-revision-17"}, ModelEntry: entry}
			selectionResult := &brokercontracts.ModelSelectionResolutionResult{Exchange: call.Exchange, Bound: &bound}
			if call.SnapshotKey == "wrong-model-selection-exchange" {
				exchange := call.Exchange
				exchange.RequestId += ":retired"
				selectionResult.Exchange = exchange
			}
			select {
			case port.ResolvedSelection <- selectionResult:
				if call.SnapshotKey == "duplicate-resolution" {
					duplicate := bound
					duplicate.Scope.SnapshotId = "retired-resolution"
					select {
					case port.ResolvedSelection <- &brokercontracts.ModelSelectionResolutionResult{Exchange: call.Exchange, Bound: &duplicate}:
						return nil
					case <-providerCtx.Done():
						return providerCtx.Err()
					}
				}
				return nil
			case <-providerCtx.Done():
				return providerCtx.Err()
			}
		case call, ok := <-port.Request:
			if !ok {
				return nil
			}
			modelCalls <- call
			if call.FeatureSelection == nil {
				return errors.New("selected test request lost its feature key")
			}
			if *call.FeatureSelection == "cancel-wait" {
				cancelModelRequestSeen <- struct{}{}
				select {
				case <-releaseCanceledModel:
				case <-providerCtx.Done():
					return providerCtx.Err()
				}
			}
			complete := true
			result := brokercontracts.ModelEvidenceResult{
				Scope: call.Scope, Exchange: call.Exchange, FeatureLookupComplete: &complete,
				Features: modelvalue.List[brokercontracts.FeatureEvidence]{
					{SelectionKey: *call.FeatureSelection, Actions: modelvalue.List[string]{"start"}, Outcomes: modelvalue.List[string]{"ready"}, Relations: modelvalue.List[brokercontracts.SymptomRelation]{{Observation: "stuck", Expected: "ready"}}},
				},
			}
			switch *call.FeatureSelection {
			case "provider-refuses":
				blocker := "fixture refusal"
				result.Blocker = &blocker
				result.Features = nil
			case "wrong-feature":
				result.Features[0].SelectionKey = "different-feature"
			case "wrong-scope":
				result.Scope.SnapshotId = "different-model-snapshot"
			case "wrong-model-exchange":
				exchange := *call.Exchange
				exchange.RequestId += ":retired"
				result.Exchange = &exchange
			}
			select {
			case port.Result <- result:
				if *call.FeatureSelection == "duplicate-evidence" {
					duplicate := result
					duplicate.Features = modelvalue.List[brokercontracts.FeatureEvidence]{{SelectionKey: "retired-feature"}}
					select {
					case port.Result <- duplicate:
						return nil
					case <-providerCtx.Done():
						return providerCtx.Err()
					}
				}
				if *call.FeatureSelection == "final-before-exit" {
					return errors.New("fixture stopped after handing off its final reply")
				}
				return nil
			case <-providerCtx.Done():
				return providerCtx.Err()
			}
		}
	}
	repositoryRunner := func(providerCtx context.Context, port brokercontracts.RepositoryEvidencePort) error {
		select {
		case <-providerCtx.Done():
			return providerCtx.Err()
		case call, ok := <-port.ResolveSelection:
			if !ok {
				return nil
			}
			repositorySelectionCalls <- call
			if call.SnapshotKey == "closed-repository" {
				return nil
			}
			project := call.Caller.ProjectId
			if call.SnapshotKey == "foreign-repository-key" {
				project = "project-b"
			}
			scope := &brokercontracts.EvidenceScope{ProjectId: project, SnapshotId: "repository-revision-4"}
			result := &brokercontracts.RepositorySelectionResolutionResult{Exchange: call.Exchange, Scope: scope}
			if call.SnapshotKey == "incomplete-repository" {
				result.Scope = nil
			}
			if call.SnapshotKey == "unavailable" {
				blocker := "fixture refusal"
				result.Blocker = &blocker
				result.Scope = nil
			}
			select {
			case port.ResolvedSelection <- result:
				return nil
			case <-providerCtx.Done():
				return providerCtx.Err()
			}
		case call, ok := <-port.Request:
			if !ok {
				return nil
			}
			repositoryCalls <- call
			if call.Selection[0] == "closed-repository-evidence" {
				return nil
			}
			bound := *call.RelatedModel
			selection := call.Selection[0]
			generation := "graph-7"
			result := brokercontracts.RepositoryEvidenceResult{
				Scope: call.Scope, Exchange: call.Exchange, MatchedModel: &bound, MatchedFeatureKey: &selection,
				GraphGeneration: &generation,
				Links:           modelvalue.List[brokercontracts.RealisationEvidence]{{FunctionId: "function-run", ActionId: "start", EstablishedInScope: true}},
			}
			if selection == "bad-repository-attestation" {
				wrongSelection := "different-feature"
				result.MatchedFeatureKey = &wrongSelection
			}
			if selection == "missing-repository-attestation" {
				result.MatchedModel = nil
			}
			if selection == "wrong-repository-scope" {
				result.Scope.SnapshotId = "different-repository-snapshot"
			}
			if selection == "wrong-repository-exchange" {
				exchange := *call.Exchange
				exchange.RequestId += ":retired"
				result.Exchange = &exchange
			}
			select {
			case port.Result <- result:
				return nil
			case <-providerCtx.Done():
				return providerCtx.Err()
			}
		}
	}
	admission := operationgateway.NewEngineerUC06AdmissionWithProviders(connections.SysengBrokerGatewayEvidence, modelRunner, repositoryRunner)
	legacyOwnerDone := make(chan error, 1)
	go func() { legacyOwnerDone <- codeevidence.Run(ctx, connections.SysengBrokerCodeEvidenceWork) }()
	identities := make(chan identityResult, 1)
	canceledHandlerReturned := make(chan struct{})
	handler := broker.NewEngineerUC06WorkflowHandler(func(ctx context.Context, payload json.RawMessage) (contracts.InvestigationReply, error) {
		reply, err := admission.AdmitEngineerInvestigation(ctx, payload)
		var request contracts.InvestigateFeature
		if json.Unmarshal(payload, &request) == nil && request.Selection != nil && *request.Selection == "cancel-wait" {
			close(canceledHandlerReturned)
		}
		return reply, err
	})
	firstServerCtx, cancelFirstServer := context.WithCancel(ctx)
	serverPath := startEngineerUnixServer(t, firstServerCtx, identities, broker.UnixHandlers{EngineerWorkflow: handler})

	engineer := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer,
	}
	selection := "feature-a"
	selectedPayload := func(feature, modelKey, repositoryKey string) json.RawMessage {
		t.Helper()
		modelEntry := "model/system_model.sysml"
		if modelKey == "canonical-model-key" {
			modelEntry = "MODEL/SYSTEM_MODEL.SYSML"
		}
		var selected *string
		if feature != "" {
			selected = &feature
		}
		payload, err := json.Marshal(contracts.InvestigateFeature{
			Model:      contracts.ModelSelection{SnapshotKey: modelKey, ModelEntry: modelEntry},
			Repository: &contracts.SnapshotSelection{SnapshotKey: repositoryKey},
			Selection:  selected,
		})
		if err != nil {
			t.Fatal(err)
		}
		return payload
	}
	sendSelected := func(feature, modelKey, repositoryKey string) ipcReply {
		t.Helper()
		identities <- identityResult{caller: engineer}
		return exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, selectedPayload(feature, modelKey, repositoryKey))
	}
	wireReply := sendSelected("feature-a", "model-key", "repository-key")
	if wireReply.Error != "" {
		t.Fatalf("selected engineer investigation was refused: %s", wireReply.Error)
	}
	var investigation contracts.InvestigationReply
	if err := json.Unmarshal(wireReply.Payload, &investigation); err != nil {
		t.Fatalf("decode UC06 investigation reply: %v", err)
	}
	if investigation.Context == nil || !reflect.DeepEqual(investigation.Context.Actions, modelvalue.List[string]{"start"}) || !reflect.DeepEqual(investigation.Context.Outcomes, modelvalue.List[string]{"ready"}) || !reflect.DeepEqual(investigation.Context.Functions, modelvalue.List[string]{"function-run"}) || len(investigation.Context.Gaps) != 0 {
		t.Fatalf("selected evidence reply = %+v", investigation)
	}
	modelSelectionCall := <-modelSelectionCalls
	modelCall := <-modelCalls
	repositorySelectionCall := <-repositorySelectionCalls
	repositoryCall := <-repositoryCalls
	bound := brokercontracts.BoundModelSelection{Scope: brokercontracts.EvidenceScope{ProjectId: engineer.ProjectId, SnapshotId: "model-revision-17"}, ModelEntry: "model/system_model.sysml"}
	repositoryScope := brokercontracts.EvidenceScope{ProjectId: engineer.ProjectId, SnapshotId: "repository-revision-4"}
	if modelSelectionCall.Caller != engineer || modelSelectionCall.SnapshotKey != "model-key" || modelSelectionCall.ModelEntry != bound.ModelEntry || modelSelectionCall.Operation != brokercontracts.ModelEvidenceOperationInspectFeatures || modelSelectionCall.Exchange.InvocationId == "" {
		t.Fatalf("model selection call = %+v", modelSelectionCall)
	}
	if modelCall.Scope != bound.Scope || modelCall.ModelEntry != bound.ModelEntry || modelCall.Operation != brokercontracts.ModelEvidenceOperationInspectFeatures || modelCall.FeatureSelection == nil || *modelCall.FeatureSelection != selection || modelCall.Exchange == nil || modelCall.Exchange.InvocationId != modelSelectionCall.Exchange.InvocationId || modelCall.Exchange.RequestId == modelSelectionCall.Exchange.RequestId {
		t.Fatalf("model evidence call = %+v", modelCall)
	}
	if repositorySelectionCall.Caller != engineer || repositorySelectionCall.SnapshotKey != "repository-key" || repositorySelectionCall.Exchange.InvocationId != modelSelectionCall.Exchange.InvocationId {
		t.Fatalf("repository selection call = %+v", repositorySelectionCall)
	}
	if repositoryCall.Scope != repositoryScope || repositoryCall.UseCaseId != "UC06" || !reflect.DeepEqual(repositoryCall.Selection, modelvalue.List[string]{selection}) || repositoryCall.RelatedModel == nil || *repositoryCall.RelatedModel != bound || repositoryCall.Exchange == nil || repositoryCall.Exchange.InvocationId != modelSelectionCall.Exchange.InvocationId || repositoryCall.Exchange.RequestId == modelCall.Exchange.RequestId {
		t.Fatalf("repository evidence call = %+v", repositoryCall)
	}
	canonicalReply := sendSelected("feature-a", "canonical-model-key", "repository-key")
	if canonicalReply.Error != "" {
		t.Fatalf("canonicalized selected model entry was refused: %s", canonicalReply.Error)
	}
	canonicalSelectionCall := <-modelSelectionCalls
	canonicalModelCall := <-modelCalls
	canonicalRepositorySelectionCall := <-repositorySelectionCalls
	canonicalRepositoryCall := <-repositoryCalls
	if canonicalSelectionCall.ModelEntry != "MODEL/SYSTEM_MODEL.SYSML" || canonicalModelCall.ModelEntry != bound.ModelEntry || canonicalRepositoryCall.RelatedModel == nil || *canonicalRepositoryCall.RelatedModel != bound || canonicalSelectionCall.Exchange.InvocationId != canonicalModelCall.Exchange.InvocationId || canonicalModelCall.Exchange.InvocationId != canonicalRepositoryCall.Exchange.InvocationId || canonicalRepositorySelectionCall.Exchange.InvocationId != canonicalSelectionCall.Exchange.InvocationId {
		t.Fatalf("canonical entry was not retained through evidence forwarding: selection=%+v model=%+v repository=%+v", canonicalSelectionCall, canonicalModelCall, canonicalRepositoryCall)
	}
	if reply := sendSelected("provider-refuses", "model-key", "repository-key"); reply.Error == "" {
		t.Fatal("model provider refusal did not fail the selected invocation")
	}
	if reply := sendSelected("feature-a", "model-key", "repository-key"); reply.Error != "" {
		t.Fatalf("selected invocation after provider refusal was refused: %s", reply.Error)
	}
	if reply := sendSelected("feature-a", "abandoned-model", "repository-key"); reply.Error == "" {
		t.Fatal("model provider exit without a reply did not fail the required lookup")
	}
	if reply := sendSelected("feature-a", "model-key", "repository-key"); reply.Error != "" {
		t.Fatalf("abandoned model lane poisoned the next invocation: %s", reply.Error)
	}
	for _, modelKey := range []string{"duplicate-resolution", "model-key"} {
		if reply := sendSelected("feature-a", modelKey, "repository-key"); reply.Error != "" {
			t.Fatalf("resolution duplicate crossed into the next provider operation (%s): %s", modelKey, reply.Error)
		}
	}
	for _, feature := range []string{"duplicate-evidence", "feature-a", "final-before-exit"} {
		if reply := sendSelected(feature, "model-key", "repository-key"); reply.Error != "" {
			t.Fatalf("model result handoff failed for %s: %s", feature, reply.Error)
		}
	}
	for _, test := range []struct {
		name       string
		feature    string
		modelKey   string
		repository string
	}{
		{name: "model feature mismatch", feature: "wrong-feature", modelKey: "model-key", repository: "repository-key"},
		{name: "model scope mismatch", feature: "wrong-scope", modelKey: "model-key", repository: "repository-key"},
		{name: "model exchange mismatch", feature: "wrong-model-exchange", modelKey: "model-key", repository: "repository-key"},
		{name: "model selection exchange mismatch", feature: "feature-a", modelKey: "wrong-model-selection-exchange", repository: "repository-key"},
		{name: "resolved model project mismatch", feature: "feature-a", modelKey: "foreign-model-key", repository: "repository-key"},
		{name: "resolved repository project mismatch", feature: "feature-a", modelKey: "model-key", repository: "foreign-repository-key"},
		{name: "repository exchange mismatch", feature: "wrong-repository-exchange", modelKey: "model-key", repository: "repository-key"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if reply := sendSelected(test.feature, test.modelKey, test.repository); reply.Error == "" {
				t.Fatal("mismatched evidence was accepted")
			}
		})
	}
	for _, feature := range []string{"bad-repository-attestation", "missing-repository-attestation", "wrong-repository-scope"} {
		t.Run("partial model context with "+feature, func(t *testing.T) {
			wire := sendSelected(feature, "model-key", "repository-key")
			if wire.Error != "" {
				t.Fatalf("unproven repository links should be omitted: %s", wire.Error)
			}
			var partial contracts.InvestigationReply
			if err := json.Unmarshal(wire.Payload, &partial); err != nil {
				t.Fatal(err)
			}
			if partial.Context == nil || !reflect.DeepEqual(partial.Context.Actions, modelvalue.List[string]{"start"}) || !reflect.DeepEqual(partial.Context.Outcomes, modelvalue.List[string]{"ready"}) || len(partial.Context.Functions) != 0 || !reflect.DeepEqual(partial.Context.Gaps, modelvalue.List[string]{"missing function"}) {
				t.Fatalf("repository provenance failure lost or exposed evidence: %+v", partial.Context)
			}
		})
	}
	if wire := sendSelected("feature-a", "model-key", "unavailable"); wire.Error != "" {
		t.Fatalf("optional repository refusal should preserve model-only context: %s", wire.Error)
	} else {
		var modelOnly contracts.InvestigationReply
		if err := json.Unmarshal(wire.Payload, &modelOnly); err != nil {
			t.Fatal(err)
		}
		if modelOnly.Context == nil || len(modelOnly.Context.Functions) != 0 || !reflect.DeepEqual(modelOnly.Context.Gaps, modelvalue.List[string]{"missing function"}) {
			t.Fatalf("optional repository refusal did not retain model context: %+v", modelOnly.Context)
		}
	}
	for _, repositoryKey := range []string{"closed-repository", "incomplete-repository"} {
		wire := sendSelected("feature-a", "model-key", repositoryKey)
		if wire.Error != "" {
			t.Fatalf("optional repository absence discarded model context: %s", wire.Error)
		}
		var modelOnly contracts.InvestigationReply
		if err := json.Unmarshal(wire.Payload, &modelOnly); err != nil {
			t.Fatal(err)
		}
		if modelOnly.Context == nil || !reflect.DeepEqual(modelOnly.Context.Actions, modelvalue.List[string]{"start"}) || !reflect.DeepEqual(modelOnly.Context.Outcomes, modelvalue.List[string]{"ready"}) || len(modelOnly.Context.Functions) != 0 || !reflect.DeepEqual(modelOnly.Context.Gaps, modelvalue.List[string]{"missing function"}) {
			t.Fatalf("optional repository absence did not retain model context for %s: %+v", repositoryKey, modelOnly.Context)
		}
	}
	wire := sendSelected("closed-repository-evidence", "model-key", "repository-key")
	if wire.Error != "" {
		t.Fatalf("closed optional repository query discarded model context: %s", wire.Error)
	}
	var repositoryClosed contracts.InvestigationReply
	if err := json.Unmarshal(wire.Payload, &repositoryClosed); err != nil {
		t.Fatal(err)
	}
	if repositoryClosed.Context == nil || !reflect.DeepEqual(repositoryClosed.Context.Actions, modelvalue.List[string]{"start"}) || !reflect.DeepEqual(repositoryClosed.Context.Outcomes, modelvalue.List[string]{"ready"}) || len(repositoryClosed.Context.Functions) != 0 || !reflect.DeepEqual(repositoryClosed.Context.Gaps, modelvalue.List[string]{"missing function"}) {
		t.Fatalf("closed repository query did not retain model context: %+v", repositoryClosed.Context)
	}
	modelCallsBeforeMissingSelection := len(modelCalls)
	modelSelectionsBeforeMissingSelection := len(modelSelectionCalls)
	missingSelection := sendSelected("", "model-key", "repository-key")
	if missingSelection.Error != "" {
		t.Fatalf("missing selection was refused: %s", missingSelection.Error)
	}
	var clarification contracts.InvestigationReply
	if err := json.Unmarshal(missingSelection.Payload, &clarification); err != nil {
		t.Fatal(err)
	}
	if clarification.Clarification == nil || *clarification.Clarification != "missing selection" || len(modelCalls) != modelCallsBeforeMissingSelection || len(modelSelectionCalls) != modelSelectionsBeforeMissingSelection {
		t.Fatalf("missing selection was not provider-free: reply=%+v modelCalls=%d/%d modelSelections=%d/%d", clarification, len(modelCalls), modelCallsBeforeMissingSelection, len(modelSelectionCalls), modelSelectionsBeforeMissingSelection)
	}
	canceledPayload := selectedPayload("cancel-wait", "model-key", "repository-key")
	identities <- identityResult{caller: engineer}
	canceledClient := make(chan struct {
		reply ipcReply
		err   error
	}, 1)
	go func() {
		reply, err := exchangeIPCResult(serverPath, ipcEngineerWorkflow, canceledPayload)
		canceledClient <- struct {
			reply ipcReply
			err   error
		}{reply: reply, err: err}
	}()
	select {
	case <-cancelModelRequestSeen:
	case <-ctx.Done():
		t.Fatal("cancellation fixture did not receive its model request")
	}
	cancelFirstServer()
	select {
	case <-canceledHandlerReturned:
	case <-ctx.Done():
		t.Fatal("canceled UC06 handler did not return")
	}
	close(releaseCanceledModel)
	select {
	case result := <-canceledClient:
		if result.err == nil && result.reply.Error == "" {
			t.Fatal("canceled UC06 request returned a successful reply")
		}
	case <-ctx.Done():
		t.Fatal("canceled IPC client did not stop")
	}
	serverPath = startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{EngineerWorkflow: handler})
	if reply := sendSelected("feature-a", "model-key", "repository-key"); reply.Error != "" {
		t.Fatalf("late provider result poisoned the next UC06 invocation: %s", reply.Error)
	}
	cancel()
	if err := <-legacyOwnerDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("legacy owner stopped with %v", err)
	}
}

func exchangeIPCResult(socketPath, channel string, payload json.RawMessage) (ipcReply, error) {
	conn, err := net.DialTimeout("unix", socketPath, time.Second)
	if err != nil {
		return ipcReply{}, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return ipcReply{}, err
	}
	if err := json.NewEncoder(conn).Encode(ipcRequest{Channel: channel, Payload: payload}); err != nil {
		return ipcReply{}, err
	}
	var reply ipcReply
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		return ipcReply{}, err
	}
	return reply, nil
}

func TestDarwinSelectedEngineerUC06DisconnectDoesNotStallListener(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	connections := broker.NewConnections()
	resolutionSeen, evidenceSeen := make(chan struct{}, 1), make(chan struct{}, 1)
	releaseResolution, releaseEvidence := make(chan struct{}, 1), make(chan struct{}, 1)
	modelRunner := func(providerCtx context.Context, port brokercontracts.ModelEvidencePort) error {
		select {
		case <-providerCtx.Done():
			return providerCtx.Err()
		case call, ok := <-port.ResolveSelection:
			if !ok {
				return nil
			}
			if call.SnapshotKey == "disconnect-resolution" {
				resolutionSeen <- struct{}{}
				select {
				case <-releaseResolution:
				case <-providerCtx.Done():
					return providerCtx.Err()
				}
			}
			bound := brokercontracts.BoundModelSelection{
				Scope:      brokercontracts.EvidenceScope{ProjectId: call.Caller.ProjectId, SnapshotId: "model-revision"},
				ModelEntry: "model/system_model.sysml",
			}
			select {
			case port.ResolvedSelection <- &brokercontracts.ModelSelectionResolutionResult{Exchange: call.Exchange, Bound: &bound}:
				return nil
			case <-providerCtx.Done():
				return providerCtx.Err()
			}
		case call, ok := <-port.Request:
			if !ok {
				return nil
			}
			if call.FeatureSelection != nil && *call.FeatureSelection == "disconnect-evidence" {
				evidenceSeen <- struct{}{}
				select {
				case <-releaseEvidence:
				case <-providerCtx.Done():
					return providerCtx.Err()
				}
			}
			if call.FeatureSelection == nil {
				return errors.New("selected request lost its feature key")
			}
			complete := true
			result := brokercontracts.ModelEvidenceResult{
				Scope: call.Scope, Exchange: call.Exchange, FeatureLookupComplete: &complete,
				Features: modelvalue.List[brokercontracts.FeatureEvidence]{
					{SelectionKey: *call.FeatureSelection, Actions: modelvalue.List[string]{"start"}, Outcomes: modelvalue.List[string]{"ready"}},
				},
			}
			select {
			case port.Result <- result:
				return nil
			case <-providerCtx.Done():
				return providerCtx.Err()
			}
		}
	}
	admission := operationgateway.NewEngineerUC06AdmissionWithProviders(connections.SysengBrokerGatewayEvidence, modelRunner, nil)
	ownerDone := make(chan error, 1)
	go func() { ownerDone <- codeevidence.Run(ctx, connections.SysengBrokerCodeEvidenceWork) }()

	resolutionReturned, evidenceReturned := make(chan struct{}), make(chan struct{})
	handler := broker.NewEngineerUC06WorkflowHandler(func(ctx context.Context, payload json.RawMessage) (contracts.InvestigationReply, error) {
		reply, err := admission.AdmitEngineerInvestigation(ctx, payload)
		var request contracts.InvestigateFeature
		if json.Unmarshal(payload, &request) == nil && request.Selection != nil {
			switch *request.Selection {
			case "disconnect-resolution":
				close(resolutionReturned)
			case "disconnect-evidence":
				close(evidenceReturned)
			}
		}
		return reply, err
	})
	identities := make(chan identityResult, 2)
	serverPath := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{EngineerWorkflow: handler})
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	payload := func(selection, modelKey string) json.RawMessage {
		t.Helper()
		request, err := json.Marshal(contracts.InvestigateFeature{
			Model:     contracts.ModelSelection{SnapshotKey: modelKey, ModelEntry: "model/system_model.sysml"},
			Selection: &selection,
		})
		if err != nil {
			t.Fatal(err)
		}
		return request
	}

	checkHealthy := func(selection string) {
		t.Helper()
		identities <- identityResult{caller: engineer}
		reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, payload(selection, "model-key"))
		if reply.Error != "" {
			t.Fatalf("healthy request after client disconnect was refused: %s", reply.Error)
		}
	}
	checkDisconnect := func(selection, modelKey string, seen <-chan struct{}, returned <-chan struct{}, release chan struct{}) {
		t.Helper()
		identities <- identityResult{caller: engineer}
		client := writeIPC(t, serverPath, ipcEngineerWorkflow, payload(selection, modelKey))
		select {
		case <-seen:
		case <-ctx.Done():
			t.Fatalf("%s request did not reach its model provider: %v", selection, ctx.Err())
		}
		if err := client.Close(); err != nil {
			t.Fatalf("close selected IPC client: %v", err)
		}
		early := false
		select {
		case <-returned:
			early = true
		case <-time.After(300 * time.Millisecond):
		}
		if !early {
			t.Errorf("fully closed client left the %s provider operation waiting", selection)
		}
		select {
		case release <- struct{}{}:
		default:
		}
		select {
		case <-returned:
		case <-ctx.Done():
			t.Fatalf("%s handler did not retire: %v", selection, ctx.Err())
		}
	}
	checkDisconnect("disconnect-resolution", "disconnect-resolution", resolutionSeen, resolutionReturned, releaseResolution)
	checkHealthy("healthy-after-resolution-disconnect")
	checkDisconnect("disconnect-evidence", "model-key", evidenceSeen, evidenceReturned, releaseEvidence)
	checkHealthy("healthy-after-evidence-disconnect")
	cancel()
	if err := <-ownerDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("Code Evidence owner stopped with %v", err)
	}
}

func writeIPC(t *testing.T, socketPath, channel string, payload json.RawMessage) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("unix", socketPath, time.Second)
	if err != nil {
		t.Fatalf("connect to protected broker socket: %v", err)
	}
	if err := json.NewEncoder(conn).Encode(ipcRequest{Channel: channel, Payload: payload}); err != nil {
		_ = conn.Close()
		t.Fatalf("write IPC request: %v", err)
	}
	return conn
}

func TestDarwinEngineerWorkflowHalfCloseCanReceiveReply(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	identities := make(chan identityResult, 1)
	release := make(chan struct{}, 1)
	started := make(chan struct{}, 1)
	handler := func(ctx context.Context, _ contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
		started <- struct{}{}
		select {
		case <-release:
			return json.RawMessage(`{"ok":true}`), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	path := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{EngineerWorkflow: handler})
	identities <- identityResult{caller: contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}}
	conn := writeIPC(t, path, ipcEngineerWorkflow, json.RawMessage(`{"request":"valid"}`))
	defer conn.Close()
	if err := conn.(*net.UnixConn).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatalf("half-closed workflow did not reach its handler: %v", ctx.Err())
	}
	release <- struct{}{}
	var reply ipcReply
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		t.Fatalf("read reply after client half-close: %v", err)
	}
	if reply.Error != "" || string(reply.Payload) != `{"ok":true}` {
		t.Fatalf("half-closed workflow reply = %+v", reply)
	}
}
