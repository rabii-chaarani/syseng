package broker

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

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

// Retain the process object, rather than reopening an untrusted or recycled PID.
func retainPipePeer(process windows.Handle) (windows.Handle, error) {
	var peer windows.Handle
	self := windows.CurrentProcess()
	err := windows.DuplicateHandle(self, process, self, &peer, windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, 0)
	if err != nil {
		return 0, fmt.Errorf("retain Windows IPC process: %w", err)
	}
	if err := livePipePeer(peer); err != nil {
		windows.CloseHandle(peer)
		return 0, err
	}
	return peer, nil
}

func livePipePeer(process windows.Handle) error {
	state, err := windows.WaitForSingleObject(process, 0)
	if err != nil || state != uint32(windows.WAIT_TIMEOUT) {
		return errors.New("Windows IPC process is not live")
	}
	return nil
}

func verifyPipePeer(process windows.Handle, pid uint32) error {
	expected, err := windows.GetProcessId(process)
	if err != nil || pid == 0 || expected != pid {
		return errors.New("Windows IPC process is not enrolled")
	}
	return livePipePeer(process)
}

const pipeClientAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE

func clientPipeSecurity(client windows.Handle) (*windows.SecurityAttributes, error) {
	var token windows.Token
	if err := windows.OpenProcessToken(client, windows.TOKEN_QUERY, &token); err != nil {
		return nil, err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return nil, err
	}
	// FILE_GENERIC_WRITE would also grant FILE_CREATE_PIPE_INSTANCE.
	descriptor, err := windows.SecurityDescriptorFromString(fmt.Sprintf("D:P(A;;0x%x;;;%s)", pipeClientAccess, user.User.Sid.String()))
	if err != nil {
		return nil, err
	}
	return &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: descriptor}, nil
}
