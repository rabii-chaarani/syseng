//go:build windows && amd64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

type windowsUC08ClientStarter func(*testing.T, string, ...string) windows.ProcessInformation

func TestWindowsEngineerUC08KeepsOneAdmittedProviderSession(t *testing.T) {
	checkWindowsEngineerUC08Routing(t, startWindowsIPCClient)
}

func TestWindowsEngineerUC08NativeAccessDiagnostic(t *testing.T) {
	checkWindowsEngineerUC08Routing(t, startWindowsUC08DiagnosticClient)
}

func checkWindowsEngineerUC08Routing(t *testing.T, startClient windowsUC08ClientStarter) {
	t.Helper()
	clientAccount := os.Getenv("SYSENG_IPC_FIXTURE_CLIENT")
	deniedAccount := os.Getenv("SYSENG_IPC_FIXTURE_DENIED")
	if clientAccount == "" || deniedAccount == "" {
		t.Fatal("native UC08 fixture requires two disposable Windows client accounts")
	}
	clientSID, _, _, err := windows.LookupSID("", clientAccount)
	if err != nil {
		t.Fatal(err)
	}
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: "project-exercise", Role: contracts.CallerRoleEngineer,
	}
	selection := brokercontracts.BoundModelSelection{
		Scope:      brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "immutable-scenario"},
		ModelEntry: "model/system_model.sysml",
	}
	request := contracts.ExerciseScenario{
		ModelKey: "model-key", ScenarioKey: "Drive", SuppliedInputs: []string{"right=7", "left=3"},
	}
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name            string
		enabled         bool
		role            contracts.CallerRole
		wantWork        bool
		malformed       string
		invalidEnvelope bool
		wrongChannel    bool
		replayWitness   bool
		deniedAccount   bool
		revokedGrant    bool
		unregistered    bool
	}{
		{name: "disabled", role: contracts.CallerRoleEngineer},
		{name: "agent-refused", enabled: true, role: contracts.CallerRoleAgent},
		{name: "case-alias-refused", enabled: true, role: contracts.CallerRoleEngineer, invalidEnvelope: true},
		{name: "review-channel-refused", enabled: true, role: contracts.CallerRoleEngineer, wrongChannel: true},
		{name: "reused-witness-refused", enabled: true, role: contracts.CallerRoleEngineer, wantWork: true, replayWitness: true},
		{name: "admitted", enabled: true, role: contracts.CallerRoleEngineer, wantWork: true},
		{name: "acl-denied", enabled: true, role: contracts.CallerRoleEngineer, deniedAccount: true},
		{name: "unregistered-peer", enabled: true, role: contracts.CallerRoleEngineer, unregistered: true},
		{name: "revoked-grant", enabled: true, role: contracts.CallerRoleEngineer, revokedGrant: true},
		{name: "foreign-preparation-variant", enabled: true, role: contracts.CallerRoleEngineer, malformed: "prepare"},
		{name: "foreign-exercise-variant", enabled: true, role: contracts.CallerRoleEngineer, malformed: "exercise"},
		{name: "mutated-request-exchange", enabled: true, role: contracts.CallerRoleEngineer, malformed: "exchange"},
		{name: "foreign-scope", enabled: true, role: contracts.CallerRoleEngineer, malformed: "scope"},
		{name: "stale-snapshot-evidence", enabled: true, role: contracts.CallerRoleEngineer, malformed: "snapshot"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			var sessions, executes atomic.Int32
			resolvedName, binding := "Fixture::Drive", "bound-prepare-id"
			observations := brokercontracts.RunObservations{
				ActionOrder:  []string{"Fixture::Drive::readFirst", "Fixture::Drive::combine"},
				StateChanges: []string{"enter Fixture::ready"},
				Outputs:      []string{"Fixture::Drive::combined = 37"},
			}
			runner := func(providerCtx context.Context, port brokercontracts.ModelEvidencePort) error {
				sessions.Add(1)
				var scopeExchange brokercontracts.EvidenceExchange
				requestIDs := map[string]bool{}
				prepared := false
				for {
					select {
					case <-providerCtx.Done():
						return providerCtx.Err()
					case resolve := <-port.ResolveExerciseModel:
						if scopeExchange.RequestId != "" || resolve == nil || resolve.Caller != caller || resolve.ModelKey != request.ModelKey ||
							resolve.Exchange.InvocationId == "" || resolve.Exchange.RequestId == "" {
							return errors.New("incorrectly admitted model resolution")
						}
						scopeExchange = resolve.Exchange
						requestIDs[scopeExchange.RequestId] = true
						resolved := selection
						if test.malformed == "scope" {
							resolved.Scope.ProjectId = "foreign-project"
						}
						port.ResolvedSelection <- &brokercontracts.ModelSelectionResolutionResult{
							Exchange: resolve.Exchange, Bound: &resolved,
						}
					case call := <-port.Request:
						if call.Exchange == nil || call.Exchange.InvocationId != scopeExchange.InvocationId ||
							call.Exchange.RequestId == "" || requestIDs[call.Exchange.RequestId] ||
							call.Scope != selection.Scope || call.ModelEntry != selection.ModelEntry ||
							call.Scenario == nil || call.Scenario.ModelKey != request.ModelKey ||
							call.Scenario.ScenarioKey != request.ScenarioKey ||
							!reflect.DeepEqual(call.Scenario.SuppliedInputs, request.SuppliedInputs) {
							return errors.New("provider call escaped the admitted invocation")
						}
						requestIDs[call.Exchange.RequestId] = true
						result := brokercontracts.ModelEvidenceResult{Scope: call.Scope, Exchange: call.Exchange}
						switch call.Operation {
						case brokercontracts.ModelEvidenceOperationPrepareExercise:
							if prepared || call.PreparedBindingId != nil {
								return errors.New("duplicate or malformed preparation")
							}
							prepared = true
							result.ScenarioPreparation = &brokercontracts.ScenarioPreparation{
								Outcome: brokercontracts.ScenarioPreparationOutcomeReady, ResolvedScenario: &resolvedName,
								PreparedBindingId: &binding,
							}
							if test.malformed == "prepare" {
								result.TraceActions = &brokercontracts.TraceActionVerificationResult{}
							}
							if test.malformed == "snapshot" {
								result.Scope.SnapshotId = "stale-snapshot"
							}
							if test.malformed == "exchange" {
								call.Exchange.RequestId += "-foreign"
							}
						case brokercontracts.ModelEvidenceOperationExercise:
							if !prepared || call.PreparedBindingId == nil || *call.PreparedBindingId != binding {
								return errors.New("execution did not consume this session's preparation")
							}
							executes.Add(1)
							result.ScenarioExecutionStatus = brokercontracts.ScenarioExecutionStatusCompleted
							result.Observations = &observations
							if test.malformed == "exercise" {
								result.TraceActions = &brokercontracts.TraceActionVerificationResult{}
							}
						default:
							return errors.New("unexpected UC08 provider operation")
						}
						port.Result <- result
					}
				}
			}
			admission := gateway.NewEngineerUC08AdmissionWithProvider(test.enabled, runner)
			handler := broker.NewEngineerUC08WorkflowHandler(func(ctx context.Context, payload json.RawMessage) (contracts.ScenarioExerciseReply, error) {
				result, err := admission.AdmitEngineerScenario(ctx, payload)
				if err == nil && test.replayWitness {
					if _, replayErr := admission.AdmitEngineerScenario(ctx, payload); replayErr == nil {
						return contracts.ScenarioExerciseReply{}, errors.New("gateway accepted a replayed witness")
					}
				}
				return result, err
			})
			wire := payload
			if test.invalidEnvelope {
				wire = bytes.Replace(payload, []byte(`"modelKey"`), []byte(`"ModelKey"`), 1)
			}
			channel := "engineer.workflow"
			if test.wrongChannel {
				channel = "engineer.review"
			}
			account := clientAccount
			grant := &contracts.AuthenticatedCaller{PrincipalId: caller.PrincipalId, ProjectId: caller.ProjectId, Role: test.role}
			want := "channel did not return a valid reply"
			switch {
			case test.deniedAccount:
				account, grant, want = deniedAccount, nil, "windows:access-denied"
			case test.unregistered:
				grant, want = nil, "peer identity unavailable"
			case test.revokedGrant:
				want = "peer identity unavailable"
			case test.role != contracts.CallerRoleEngineer || test.wrongChannel:
				want = "channel is unavailable to this peer"
			case test.wantWork:
				reply, err := json.Marshal(contracts.ScenarioExerciseReply{
					Outcome: contracts.ScenarioOutcomeCompleted, Observations: &observations,
				})
				if err != nil {
					t.Fatal(err)
				}
				want = string(reply)
			}
			resolutions := exchangeWindowsUC08(t, ctx, startClient, clientSID, account, grant, test.revokedGrant, handler, channel, string(wire), want)
			wantResolutions := int32(1)
			if test.deniedAccount {
				wantResolutions = 0
			}
			wantSessions, wantExecutions := int32(0), int32(0)
			if test.wantWork || test.malformed != "" {
				wantSessions = 1
			}
			if test.wantWork || test.malformed == "exercise" {
				wantExecutions = 1
			}
			if resolutions != wantResolutions || sessions.Load() != wantSessions || executes.Load() != wantExecutions {
				t.Fatalf("resolver=%d sessions=%d executions=%d, want %d/%d/%d", resolutions, sessions.Load(), executes.Load(), wantResolutions, wantSessions, wantExecutions)
			}
			t.Logf("validated reply=%s resolver=%d sessions=%d executions=%d", want, resolutions, sessions.Load(), executes.Load())
		})
	}
}

func exchangeWindowsUC08(t *testing.T, ctx context.Context, startClient windowsUC08ClientStarter, clientSID *windows.SID, account string, caller *contracts.AuthenticatedCaller, revoked bool,
	handler func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error), channel, wire, want string,
) int32 {
	t.Helper()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	name := fmt.Sprintf(`\\.\pipe\syseng-uc08-%d-%d`, os.Getpid(), time.Now().UnixNano())
	type registration struct {
		pid     uint32
		created windows.Filetime
		handle  windows.Handle
		grant   broker.WindowsGrant
	}
	registered := make(chan registration, 1)
	var resolutions atomic.Int32
	resolve := func(_ context.Context, peer broker.WindowsPeer) (broker.WindowsGrant, error) {
		resolutions.Add(1)
		select {
		case record := <-registered:
			if peer.ProcessID == record.pid && peer.CreationTime == record.created {
				live, err := windows.WaitForSingleObject(record.handle, 0)
				if err == nil && live == uint32(windows.WAIT_TIMEOUT) {
					t.Logf("registered live Windows peer PID %d role=%s", peer.ProcessID, record.grant.Caller.Role)
					return record.grant, nil
				}
			}
		default:
		}
		return broker.WindowsGrant{}, errors.New("unregistered Windows peer")
	}
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeNamedPipe(ctx, name, clientSID, resolve, broker.WindowsHandlers{EngineerWorkflow: handler})
	}()
	defer func() {
		stop()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("broker shutdown: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("broker did not stop after cancellation")
		}
	}()
	process := startClient(t, account, name, channel, wire, want, "")
	if caller != nil {
		var created, exit, kernel, user windows.Filetime
		if err := windows.GetProcessTimes(process.Process, &created, &exit, &kernel, &user); err != nil {
			t.Fatal(err)
		}
		life, retire := context.WithCancel(ctx)
		defer retire()
		if revoked {
			retire()
		}
		registered <- registration{process.ProcessId, created, process.Process, broker.WindowsGrant{Caller: *caller, Context: life}}
	}
	finishWindowsIPCClient(t, process)
	return resolutions.Load()
}

func startWindowsUC08DiagnosticClient(t *testing.T, account string, args ...string) windows.ProcessInformation {
	t.Helper()
	dir := os.Getenv("SYSENG_IPC_FIXTURE_DIR")
	password := os.Getenv("SYSENG_IPC_FIXTURE_PASSWORD")
	if dir == "" || password == "" || account == "" {
		t.Fatal("native IPC test requires disposable accounts and an accessible fixture directory")
	}
	app := filepath.Join(dir, "ipc.test.exe")
	cmd := windows.ComposeCommandLine(append([]string{app, "-test.run=^TestWindowsUC08DiagnosticClientProcess$", "--"}, args...))
	var startup windows.StartupInfo
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	// Keep strings in local pointer variables for the duration of the native call.
	user := windows.StringToUTF16Ptr(account)
	domain := windows.StringToUTF16Ptr(".")
	secret := windows.StringToUTF16Ptr(password)
	application := windows.StringToUTF16Ptr(app)
	command := windows.StringToUTF16Ptr(cmd)
	directory := windows.StringToUTF16Ptr(dir)
	result, _, callErr := createIPCClientProcess.Call(
		uintptr(unsafe.Pointer(user)), uintptr(unsafe.Pointer(domain)), uintptr(unsafe.Pointer(secret)), 0,
		uintptr(unsafe.Pointer(application)), uintptr(unsafe.Pointer(command)),
		windows.CREATE_SUSPENDED|windows.CREATE_NO_WINDOW, 0, uintptr(unsafe.Pointer(directory)),
		uintptr(unsafe.Pointer(&startup)), uintptr(unsafe.Pointer(&process)),
	)
	if result == 0 {
		t.Fatalf("start disposable client %q: %v", account, callErr)
	}
	t.Cleanup(func() {
		_ = windows.TerminateProcess(process.Process, 255)
		_, _ = windows.WaitForSingleObject(process.Process, 2000)
		_ = windows.CloseHandle(process.Thread)
		_ = windows.CloseHandle(process.Process)
	})
	return process
}

func TestWindowsUC08DiagnosticClientProcess(t *testing.T) {
	args := flag.Args()
	if len(args) == 0 {
		return
	}
	if len(args) != 5 {
		os.Exit(30)
	}
	if code := runWindowsUC08DiagnosticClient(args[0], args[1], args[2], args[3]); code != 0 {
		os.Exit(code)
	}
}

func runWindowsUC08DiagnosticClient(pipe, channel, payload, want string) int {
	suffix, ok := strings.CutPrefix(pipe, `\\.\pipe\syseng-uc08-`)
	if !ok || suffix == "" || strings.ContainsAny(suffix, `\/:`) {
		return 31
	}
	win32Name, err := windows.UTF16PtrFromString(pipe)
	if err != nil {
		return 32
	}
	nativeName, err := windows.NewNTUnicodeString(`\??\pipe\syseng-uc08-` + suffix)
	if err != nil {
		return 33
	}
	quality := windows.SECURITY_QUALITY_OF_SERVICE{ImpersonationLevel: windows.SecurityIdentification}
	quality.Length = uint32(unsafe.Sizeof(quality))
	attr := windows.OBJECT_ATTRIBUTES{
		ObjectName: nativeName, Attributes: windows.OBJ_CASE_INSENSITIVE | windows.OBJ_FORCE_ACCESS_CHECK, SecurityQoS: &quality,
	}
	attr.Length = uint32(unsafe.Sizeof(attr))
	open := func(access uint32) (windows.Handle, error) {
		var handle windows.Handle
		var status windows.IO_STATUS_BLOCK
		err := windows.NtCreateFile(&handle, access, &attr, &status, nil, 0, 0,
			windows.FILE_OPEN, windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
		return handle, err
	}
	access := uint32(windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.SYNCHRONIZE)
	deadline := time.Now().Add(3 * time.Second)
	for {
		attributeHandle, err := open(access | windows.FILE_READ_ATTRIBUTES)
		if err == nil {
			_ = windows.CloseHandle(attributeHandle)
			return 34
		}
		if errors.Is(err, windows.STATUS_ACCESS_DENIED) {
			break
		}
		if time.Now().After(deadline) || (!errors.Is(err, windows.STATUS_OBJECT_NAME_NOT_FOUND) &&
			!errors.Is(err, windows.STATUS_PIPE_NOT_AVAILABLE) && !errors.Is(err, windows.STATUS_PIPE_BUSY)) {
			return 35
		}
		time.Sleep(10 * time.Millisecond)
	}
	win32Handle, err := windows.CreateFile(win32Name, access, 0, nil, windows.OPEN_EXISTING,
		windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err == nil {
		_ = windows.CloseHandle(win32Handle)
		return 36
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return 37
	}

	// Only the requested Windows rights differ from the first native open; the DACL is unchanged.
	handle, err := open(access)
	if want == "windows:access-denied" {
		if errors.Is(err, windows.STATUS_ACCESS_DENIED) {
			return 0
		}
		if err == nil {
			_ = windows.CloseHandle(handle)
		}
		return 38
	}
	if err != nil {
		if errors.Is(err, windows.STATUS_ACCESS_DENIED) {
			return 39
		}
		return 40
	}
	conn := os.NewFile(uintptr(handle), pipe)
	defer conn.Close()
	request := struct {
		Channel string          `json:"channel"`
		Payload json.RawMessage `json:"payload"`
	}{Channel: channel, Payload: json.RawMessage(payload)}
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return 41
	}
	var reply struct {
		Payload json.RawMessage `json:"payload"`
		Error   string          `json:"error"`
	}
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		return 42
	}
	if reply.Error == want && len(reply.Payload) == 0 || string(reply.Payload) == want && reply.Error == "" {
		return 0
	}
	return 43
}
