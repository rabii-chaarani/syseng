package broker

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func authorizedUnixAgentCaller(caller contracts.AuthenticatedCaller) bool {
	return caller.Role == contracts.CallerRoleAgent && strings.TrimSpace(caller.PrincipalId) != "" &&
		strings.TrimSpace(caller.ProjectId) != ""
}
