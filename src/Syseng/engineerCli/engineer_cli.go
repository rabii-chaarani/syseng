package engineerCli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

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
	if len(args) == 0 || args[0] != "investigate" {
		return fmt.Errorf("unsupported engineer command")
	}

	flags := flag.NewFlagSet("investigate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	snapshotKey := flags.String("snapshot-key", "", "model snapshot key")
	modelEntry := flags.String("model-entry", "", "model entry")
	selection := flags.String("selection", "", "feature selection")
	repositorySnapshotKey := flags.String("repository-snapshot-key", "", "repository snapshot key")
	var symptoms modelvalue.List[string]
	flags.Func("symptom", "observed symptom (repeatable)", func(value string) error {
		symptoms = append(symptoms, value)
		return nil
	})
	if err := flags.Parse(args[1:]); err != nil {
		return fmt.Errorf("invalid investigate command: %w", err)
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected investigate arguments")
	}
	if *snapshotKey == "" || *modelEntry == "" {
		return fmt.Errorf("investigate requires --snapshot-key and --model-entry")
	}
	if peer.Request == nil || peer.Reply == nil {
		return fmt.Errorf("engineer workflow peer is incomplete")
	}

	request := contracts.InvestigateFeature{
		Model:    contracts.ModelSelection{SnapshotKey: *snapshotKey, ModelEntry: *modelEntry},
		Symptoms: symptoms,
	}
	if *selection != "" {
		request.Selection = selection
	}
	if *repositorySnapshotKey != "" {
		request.Repository = &contracts.SnapshotSelection{SnapshotKey: *repositorySnapshotKey}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case peer.Request <- request:
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case reply, ok := <-peer.Reply:
		if !ok {
			return fmt.Errorf("engineer workflow reply channel is closed")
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
}
