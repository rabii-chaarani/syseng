package projectRecords

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func readPlanningConfiguration(ctx context.Context, db *sql.DB, caller api.AuthenticatedCaller, key bc.PlanningInputReadKey) (*bc.ProjectRecordsResult, error) {
	if !validCaller(caller) || caller != key.Caller || key.PlanningRequestId == "" || key.Exchange.InvocationId == "" || key.Exchange.RequestId == "" || key.PinnedRevisionKey == nil || *key.PinnedRevisionKey == "" || key.ConfigurationIdentity != nil || key.RevisionKey != nil {
		return blockedRecords(invalidCallerBlocker), nil
	}
	current, err := readRecord[bc.ConfigurePlanningRules](ctx, db, caller.ProjectId, "", "", planningRules, "current")
	if err != nil {
		return nil, err
	}
	result := &bc.ProjectRecordsResult{ConfiguredRules: []bc.ConfiguredPlanningRule{}}
	if current != nil {
		result.ConfiguredRules = current.Rules
	}
	hash, err := bc.PlanningInputIdentity(result.ConfiguredRules)
	if err != nil {
		return nil, err
	}
	result.PlanningRead = &bc.PlanningInputReadReceipt{Read: key, Status: bc.PlanningInputReadStatusObserved, PayloadIdentity: &hash, EstablishedConfiguration: &hash, EstablishedPin: key.PinnedRevisionKey}
	return result, nil
}
