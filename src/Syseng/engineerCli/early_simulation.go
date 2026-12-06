package engineerCli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func runEarlySimulation(ctx context.Context, args []string, call func(context.Context, contracts.RequestEarlySimulation) (contracts.WorkflowReply, error), writer io.Writer) error {
	flags := flag.NewFlagSet(contracts.EarlySimulationOperation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var request contracts.RequestEarlySimulation
	flags.StringVar(&request.Revision.StageName, "stage", "", "retained design stage")
	flags.StringVar(&request.Revision.RevisionKey, "revision", "", "retained revision")
	flags.StringVar(&request.Revision.Fingerprint, "fingerprint", "", "retained revision fingerprint")
	flags.StringVar(&request.ScenarioId, "scenario", "", "agreed scenario")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("invalid %s command: %w", contracts.EarlySimulationOperation, err)
	}
	if flags.NArg() != 0 || !request.HasSelection() {
		return fmt.Errorf("%s requires --stage, --revision, --fingerprint and --scenario", contracts.EarlySimulationOperation)
	}
	reply, err := call(ctx, request)
	if err != nil {
		return err
	}
	switch typed := reply.(type) {
	case contracts.EarlySimulationReply:
		return json.NewEncoder(writer).Encode(typed)
	case *contracts.EarlySimulationReply:
		if typed != nil {
			return json.NewEncoder(writer).Encode(typed)
		}
	}
	return fmt.Errorf("unexpected early simulation reply type %T", reply)
}
