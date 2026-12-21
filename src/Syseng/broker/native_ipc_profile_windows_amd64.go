package broker

import (
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

// WindowsPipeConfig is provisioned by the trusted local launcher, never from
// request bytes. Client is its process handle for the enrolled caller. Each
// exchange needs a fresh pipe name and an explicit channel assignment.
type WindowsPipeConfig struct {
	Enabled bool
	Name    string
	Client  windows.Handle
	Caller  contracts.AuthenticatedCaller
	Channel string
}

func (cfg WindowsPipeConfig) validate() error {
	if !cfg.Enabled {
		return errors.New("Windows IPC is disabled")
	}
	if strings.TrimSpace(cfg.Caller.PrincipalId) == "" || strings.TrimSpace(cfg.Caller.ProjectId) == "" {
		return errors.New("Windows IPC requires an enrolled caller")
	}
	var role contracts.CallerRole
	switch cfg.Channel {
	case "agent.dispatch", "host.observation":
		role = contracts.CallerRoleAgent
	case "engineer.workflow", "engineer.review":
		role = contracts.CallerRoleEngineer
	default:
		return errors.New("unknown Windows IPC channel")
	}
	if cfg.Caller.Role != role {
		return errors.New("Windows IPC channel does not match the enrolled role")
	}
	return nil
}

func localPipeName(name string) (*uint16, error) {
	if strings.TrimSpace(name) == "" || name == "." || name == ".." || strings.ContainsAny(name, `\/:`) {
		return nil, errors.New("Windows IPC requires one local pipe name")
	}
	return windows.UTF16PtrFromString(`\\.\pipe\` + name)
}
