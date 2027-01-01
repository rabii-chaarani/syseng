package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// PlanningDesign reads the active decisions and their policy in one Records
// transaction. The enrolled qualification supplies the independent expectations.
func (w WorkspaceReader) PlanningDesign(ctx context.Context, who api.AuthenticatedCaller, settings api.ApprovalSettings) (ValidatedDesign, error) {
	var none ValidatedDesign
	if ctx == nil || w.Records == nil || !w.authorized(ctx, who) {
		return none, errStandalone
	}
	var q st.Qualification
	if json.Unmarshal(w.Qualification, &q) != nil || q.Design != w.DesignID {
		return none, errStandalone
	}
	snapshot, err := w.Records.ReadWorkspaceDesign(ctx, who, w.Author, w.Profile, w.DesignID)
	if err != nil {
		return none, err
	}
	if !reflect.DeepEqual(snapshot.Settings, settings) || snapshot.Current.PolicyRevision == "" {
		return none, errStandalone
	}
	f := StandaloneFinal{Settings: snapshot.Settings, Reviewer: who, Qualification: q, History: snapshot.History, Current: snapshot.Current}
	design, err := f.ValidatedDesign()
	if !w.authorized(ctx, who) {
		return none, errStandalone
	}
	return design, err
}
