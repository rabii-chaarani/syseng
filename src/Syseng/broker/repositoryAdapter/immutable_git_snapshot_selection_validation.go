package repositoryAdapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
	"strings"
)

func validGitSelectionExchange(exchange contracts.EvidenceExchange) bool {
	return strings.TrimSpace(exchange.InvocationId) != "" && strings.TrimSpace(exchange.RequestId) != ""
}

func validGitSelectionCaller(caller contractbase.AuthenticatedCaller) bool {
	return strings.TrimSpace(caller.PrincipalId) != "" && strings.TrimSpace(caller.ProjectId) != "" &&
		(caller.Role == contractbase.CallerRoleAgent || caller.Role == contractbase.CallerRoleEngineer)
}
