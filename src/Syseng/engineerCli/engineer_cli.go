package engineerCli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func Run(ctx context.Context, args []string, peer contracts.EngineerWorkflowPortPeer, writer io.Writer) error {
	if ctx == nil {
		return fmt.Errorf("context is nil")
	}
	if writer == nil {
		return fmt.Errorf("output writer is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	command := ""
	commandArgs := 1
	if len(args) > 0 {
		command = args[0]
		if command == "plan start" {
			return fmt.Errorf("unsupported engineer command")
		}
		if command == "plan" && len(args) > 1 && (args[1] == "continue" || args[1] == "rules") {
			return runPlanningFollowUp(ctx, args[1:], peer, writer)
		}
		if command == "plan" && len(args) > 1 && args[1] == "start" {
			command = "plan start"
			commandArgs = 2
		}
	}
	if command == contracts.EarlySimulationOperation {
		return runEarlySimulation(ctx, args[commandArgs:], func(ctx context.Context, request contracts.RequestEarlySimulation) (contracts.WorkflowReply, error) {
			if peer.Request == nil || peer.Reply == nil {
				return nil, fmt.Errorf("engineer workflow peer is incomplete")
			}
			return exchange(ctx, peer, request)
		}, writer)
	}
	if command != "investigate" && command != "review-design" && command != "exercise" && command != "trace" && command != "verify" && command != "plan start" {
		return fmt.Errorf("unsupported engineer command")
	}

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var snapshotKey, modelEntry, modelKey, scenarioKey *string
	var symptoms modelvalue.List[string]
	var suppliedInputs modelvalue.List[string]
	var selection, repositorySnapshotKey *string
	var endpointKind *string
	var traceInput contracts.TraceCorrespondences
	var behaviour, caseID, requestedBuild *string
	var modelRevision *string
	var scenarioSelections modelvalue.Nonempty[string]
	var requestedBuildProvided bool
	if command == "plan start" {
		modelRevision = flags.String("model-revision", "", "model revision")
		flags.Func("scenario-selection", "selected scenario (repeatable)", func(value string) error {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("scenario selection is blank")
			}
			scenarioSelections = append(scenarioSelections, value)
			return nil
		})
	} else if command == "exercise" {
		modelKey = flags.String("model-key", "", "model key")
		scenarioKey = flags.String("scenario-key", "", "scenario key")
		flags.Func("input", "supplied scenario input (repeatable)", func(value string) error {
			suppliedInputs = append(suppliedInputs, value)
			return nil
		})
	} else {
		snapshotKey = flags.String("snapshot-key", "", "model snapshot key")
		modelEntry = flags.String("model-entry", "", "model entry")
		if command == "investigate" {
			selection = flags.String("selection", "", "feature selection")
			repositorySnapshotKey = flags.String("repository-snapshot-key", "", "repository snapshot key")
			flags.Func("symptom", "observed symptom (repeatable)", func(value string) error {
				symptoms = append(symptoms, value)
				return nil
			})
		}
		if command == "trace" {
			repositorySnapshotKey = flags.String("repository-snapshot-key", "", "repository snapshot key")
			endpointKind = flags.String("endpoint-kind", "", "trace endpoint kind")
			selection = flags.String("selection", "", "requested endpoint identifier")
		}
		if command == "verify" {
			repositorySnapshotKey = flags.String("repository-snapshot-key", "", "repository snapshot key")
			behaviour = flags.String("behaviour", "", "linked behaviour")
			caseID = flags.String("case-id", "", "verification case ID")
			requestedBuild = flags.String("requested-build", "", "requested build")
		}
	}
	if err := flags.Parse(args[commandArgs:]); err != nil {
		return fmt.Errorf("invalid %s command: %w", command, err)
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected %s arguments", command)
	}
	if command == "verify" {
		flags.Visit(func(flag *flag.Flag) {
			if flag.Name == "requested-build" {
				requestedBuildProvided = true
			}
		})
	}
	if command == "exercise" {
		if strings.TrimSpace(*modelKey) == "" || strings.TrimSpace(*scenarioKey) == "" {
			return fmt.Errorf("exercise requires --model-key and --scenario-key")
		}
	} else if command == "plan start" {
		if strings.TrimSpace(*modelRevision) == "" || len(scenarioSelections) == 0 {
			return fmt.Errorf("plan start requires --model-revision and at least one --scenario-selection")
		}
	} else if strings.TrimSpace(*snapshotKey) == "" || strings.TrimSpace(*modelEntry) == "" {
		return fmt.Errorf("%s requires --snapshot-key and --model-entry", command)
	}
	if command == "verify" && (strings.TrimSpace(*repositorySnapshotKey) == "" || strings.TrimSpace(*behaviour) == "" || strings.TrimSpace(*caseID) == "") {
		return fmt.Errorf("verify requires --repository-snapshot-key, --behaviour, and --case-id")
	}
	if command == "trace" {
		if strings.TrimSpace(*repositorySnapshotKey) == "" || *endpointKind == "" || strings.TrimSpace(*selection) == "" {
			return fmt.Errorf("trace requires --repository-snapshot-key, --endpoint-kind, and --selection")
		}
		switch *endpointKind {
		case "functionEndpoint":
			traceInput.EndpointKind = "functionEndpoint"
		case "actionEndpoint":
			traceInput.EndpointKind = "actionEndpoint"
		default:
			return fmt.Errorf("trace has invalid --endpoint-kind %q", *endpointKind)
		}
	}
	if peer.Request == nil || peer.Reply == nil {
		return fmt.Errorf("engineer workflow peer is incomplete")
	}
	if command == "exercise" && os.Getenv("SYSENG_ENABLE_EXERCISE") != "1" {
		return fmt.Errorf("exercise command is disabled")
	}
	if command == "review-design" && os.Getenv("SYSENG_ENABLE_REVIEW_DESIGN") != "1" {
		return fmt.Errorf("review-design command is disabled")
	}
	if command == "trace" && os.Getenv("SYSENG_ENABLE_TRACE") != "1" {
		return fmt.Errorf("trace command is disabled")
	}
	if command == "verify" && os.Getenv("SYSENG_ENABLE_VERIFY") != "1" {
		return fmt.Errorf("verify command is disabled")
	}
	if command == "plan start" && os.Getenv("SYSENG_ENABLE_PLAN_START") != "1" {
		return fmt.Errorf("plan start command is disabled")
	}

	var request contracts.EngineerCall
	if command == "plan start" {
		request = contracts.StartPlanning{ModelRevision: *modelRevision, ScenarioSelections: scenarioSelections}
	} else if command == "exercise" {
		request = contracts.ExerciseScenario{ModelKey: *modelKey, ScenarioKey: *scenarioKey, SuppliedInputs: suppliedInputs}
	} else {
		model := contracts.ModelSelection{SnapshotKey: *snapshotKey, ModelEntry: *modelEntry}
		if command == "review-design" {
			request = contracts.ReviewDesign{Model: model}
		} else if command == "trace" {
			traceInput.Model = model
			traceInput.Repository = contracts.SnapshotSelection{SnapshotKey: *repositorySnapshotKey}
			traceInput.Selection = *selection
			request = traceInput
		} else if command == "verify" {
			verification := contracts.VerifyLinkedBehaviour{
				Model:      model,
				Repository: contracts.SnapshotSelection{SnapshotKey: *repositorySnapshotKey},
				Behaviour:  *behaviour,
				CaseId:     *caseID,
			}
			if requestedBuildProvided {
				verification.RequestedBuild = requestedBuild
			}
			request = verification
		} else {
			investigate := contracts.InvestigateFeature{Model: model, Symptoms: symptoms}
			if *selection != "" {
				investigate.Selection = selection
			}
			if *repositorySnapshotKey != "" {
				investigate.Repository = &contracts.SnapshotSelection{SnapshotKey: *repositorySnapshotKey}
			}
			request = investigate
		}
	}

	reply, err := exchange(ctx, peer, request)
	if err != nil {
		return err
	}
	if command == "plan start" {
		var planning contracts.PlanningReply
		switch typed := reply.(type) {
		case contracts.PlanningReply:
			planning = typed
		case *contracts.PlanningReply:
			if typed == nil {
				return fmt.Errorf("engineer workflow returned a nil planning reply")
			}
			planning = *typed
		default:
			return fmt.Errorf("unexpected engineer workflow reply type %T", reply)
		}
		return json.NewEncoder(writer).Encode(planning)
	}
	if command == "exercise" {
		var exercise contracts.ScenarioExerciseReply
		switch typed := reply.(type) {
		case contracts.ScenarioExerciseReply:
			exercise = typed
		case *contracts.ScenarioExerciseReply:
			if typed == nil {
				return fmt.Errorf("engineer workflow returned a nil scenario exercise reply")
			}
			exercise = *typed
		default:
			return fmt.Errorf("unexpected engineer workflow reply type %T", reply)
		}
		return json.NewEncoder(writer).Encode(exercise)
	}
	if command == "trace" {
		var traceReply contracts.CorrespondenceReply
		switch typed := reply.(type) {
		case contracts.CorrespondenceReply:
			traceReply = typed
		case *contracts.CorrespondenceReply:
			if typed == nil {
				return fmt.Errorf("engineer workflow returned a nil correspondence reply")
			}
			traceReply = *typed
		default:
			return fmt.Errorf("unexpected engineer workflow reply type %T", reply)
		}
		return json.NewEncoder(writer).Encode(traceReply)
	}
	if command == "verify" {
		var verification contracts.LinkedVerificationReply
		switch typed := reply.(type) {
		case contracts.LinkedVerificationReply:
			verification = typed
		case *contracts.LinkedVerificationReply:
			if typed == nil {
				return fmt.Errorf("engineer workflow returned a nil linked verification reply")
			}
			verification = *typed
		default:
			return fmt.Errorf("unexpected engineer workflow reply type %T", reply)
		}
		return json.NewEncoder(writer).Encode(verification)
	}
	if command == "review-design" {
		var review contracts.DesignReviewReply
		switch typed := reply.(type) {
		case contracts.DesignReviewReply:
			review = typed
		case *contracts.DesignReviewReply:
			if typed == nil {
				return fmt.Errorf("engineer workflow returned a nil design review reply")
			}
			review = *typed
		default:
			return fmt.Errorf("unexpected engineer workflow reply type %T", reply)
		}
		return json.NewEncoder(writer).Encode(review)
	}
	var investigation contracts.InvestigationReply
	switch typed := reply.(type) {
	case contracts.InvestigationReply:
		investigation = typed
	case *contracts.InvestigationReply:
		if typed == nil {
			return fmt.Errorf("engineer workflow returned a nil investigation reply")
		}
		investigation = *typed
	default:
		return fmt.Errorf("unexpected engineer workflow reply type %T", reply)
	}
	return json.NewEncoder(writer).Encode(investigation)
}

func exchange(ctx context.Context, peer contracts.EngineerWorkflowPortPeer, request contracts.EngineerCall) (contracts.WorkflowReply, error) {
	if err := sendWorkflowRequest(ctx, peer.Request, request); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case reply, ok := <-peer.Reply:
		if !ok {
			return nil, fmt.Errorf("engineer workflow reply channel is closed")
		}
		return reply, nil
	}
}

// A closed request lane is a transport failure. Go has no closed-channel
// probe that can safely precede the send.
func sendWorkflowRequest(ctx context.Context, out chan<- contracts.EngineerCall, request contracts.EngineerCall) (err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("engineer workflow request channel is closed")
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case out <- request:
		return nil
	}
}
