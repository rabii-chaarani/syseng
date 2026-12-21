package engineerCli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func runPlanningFollowUp(ctx context.Context, args []string, peer api.EngineerWorkflowPortPeer, writer io.Writer) error {
	if !bc.PlanningAdmissionEnabled() || peer.Request == nil || peer.Reply == nil {
		return errors.New("planning command unavailable")
	}
	flags := flag.NewFlagSet("plan "+args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var request api.EngineerCall
	var rules bc.ConfigurePlanningRules
	var retry api.ContinuePlanning
	if args[0] == "rules" {
		request = &rules
		flags.Func("rule", "configured rule (repeatable)", func(value string) error {
			if strings.TrimSpace(value) == "" {
				return errors.New("blank rule")
			}
			rules.Rules = append(rules.Rules, bc.ConfiguredPlanningRule{Content: value})
			return nil
		})
	} else {
		request = &retry
		flags.StringVar(&retry.RequestId, "request-id", "", "planning request ID")
		flags.Func("correction", "unresolved=replacement (repeatable)", func(value string) error {
			from, to, ok := strings.Cut(value, "=")
			if !ok || strings.TrimSpace(from) == "" || strings.TrimSpace(to) == "" {
				return errors.New("expected unresolved=replacement")
			}
			retry.Corrections = append(retry.Corrections, pc.ScenarioSelectionCorrection{UnresolvedSelection: from, ReplacementSelection: to})
			return nil
		})
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || args[0] == "continue" && strings.TrimSpace(retry.RequestId) == "" {
		return errors.New("invalid planning arguments")
	}
	reply, err := exchange(ctx, peer, request)
	if err != nil {
		return err
	}
	switch r := reply.(type) {
	case api.PlanningRuleReply:
		if args[0] == "rules" {
			return json.NewEncoder(writer).Encode(r)
		}
	case api.PlanningReply:
		if args[0] == "continue" && r.RequestId == retry.RequestId {
			return json.NewEncoder(writer).Encode(r)
		}
	}
	return errors.New("unexpected planning reply")
}
