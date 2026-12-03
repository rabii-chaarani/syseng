package repositoryAdapter

import (
	"context"
	"strings"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// Run serves scoped repository evidence requests using the supplied provider observation.
func Run(ctx context.Context, port contracts.RepositoryEvidencePort, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)) {
	for {
		select {
		case <-ctx.Done():
			return
		case call, ok := <-port.Request:
			if !ok {
				return
			}

			result := contracts.RepositoryEvidenceResult{Scope: call.Scope}
			switch {
			case strings.TrimSpace(call.Scope.ProjectId) == "" || strings.TrimSpace(call.Scope.SnapshotId) == "":
				result.Gaps = modelvalue.List[string]{"requested repository scope is incomplete"}
			case observe == nil:
				result.Gaps = modelvalue.List[string]{"repository evidence provider is unavailable"}
			default:
				observed, err := observe(ctx, call)
				switch {
				case err != nil:
					result.Gaps = modelvalue.List[string]{"repository evidence observation failed"}
				case observed.Scope != call.Scope:
					result.Gaps = modelvalue.List[string]{"repository evidence scope does not match the request"}
				case observed.GraphGeneration == nil || strings.TrimSpace(*observed.GraphGeneration) == "":
					result.Gaps = modelvalue.List[string]{"repository evidence graph generation is unavailable"}
				default:
					result = observed
					result.Scope = call.Scope
					if result.Examination != nil && result.Examination.SnapshotId != call.Scope.SnapshotId {
						result.Examination = nil
						result.Gaps = append(append(modelvalue.List[string](nil), result.Gaps...), "repository examination snapshot does not match the request")
					}
				}
			}

			select {
			case <-ctx.Done():
				return
			case port.Result <- result:
			}
		}
	}
}
