package artifactgeneration

import (
	"errors"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func scaffoldReply(state modelruntime.Snapshot) (api.ScaffoldReply, error) {
	scaffold, err := modelvalue.ToGo[*facts.RepositoryScaffold](state.Slots["scaffold"], nil)
	if err != nil {
		return api.ScaffoldReply{}, err
	}
	blocker, err := modelvalue.ToGo[*string](state.Slots["blocker"], nil)
	if err != nil {
		return api.ScaffoldReply{}, err
	}
	switch {
	case state.State == "scaffoldReturned" && scaffold != nil && blocker == nil:
		return api.ScaffoldReply{Scaffold: scaffold}, nil
	case state.State == "generationBlocked" && scaffold == nil && blocker != nil && *blocker != "":
		return api.ScaffoldReply{Blocker: blocker}, nil
	default:
		return api.ScaffoldReply{}, errors.New("UC04 inconsistent lifecycle outcome")
	}
}
