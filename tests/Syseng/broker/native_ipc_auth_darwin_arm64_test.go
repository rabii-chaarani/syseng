//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

const (
	darwinIPCAuthProbeEnv = "SYSENG_DARWIN_IPC_AUTH_PROBE"
	darwinIPCAuthPathEnv  = "SYSENG_DARWIN_IPC_AUTH_PATH"
	darwinIPCAuthAdmitEnv = "SYSENG_DARWIN_IPC_AUTH_ADMIT"
	darwinIPCAuthCasesEnv = "SYSENG_DARWIN_IPC_AUTH_CASES"
	darwinIPCAuthPayload  = `{"caller":{"principalId":"forged","role":"engineer"},"operation":"read"}`
)

type darwinIPCAuthCase struct {
	Channel string `json:"channel"`
	Allowed bool   `json:"allowed"`
	Reply   string `json:"reply,omitempty"`
}

type darwinIPCAuthRequest struct {
	Channel string          `json:"channel"`
	Payload json.RawMessage `json:"payload"`
}

type darwinIPCAuthReply struct {
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

func TestDarwinUnixPeerAuthenticationUsesProvisionedProcessGenerations(t *testing.T) {
	if os.Getenv(darwinIPCAuthProbeEnv) != "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	dir, err := os.MkdirTemp("/private/tmp", "sx-auth-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	image := filepath.Join(dir, "peer")
	if err := copyDarwinIPCAuthTestImage(os.Args[0], image); err != nil {
		t.Fatal(err)
	}
	if err := signDarwinIPCAuthTestImage(image); err != nil {
		t.Fatal(err)
	}
	imageHash, err := darwinIPCAuthTestImageHash(image)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("shared host, engineer, and unadmitted fixture image CDHash=%s", imageHash)

	resolver, err := broker.NewDarwinUnixPeerResolver(broker.DarwinUnixPeerResolverConfig{
		ProjectID:          "project-a",
		ProcessImageCDHash: imageHash,
	})
	if err != nil {
		t.Fatal(err)
	}

	socketPath := filepath.Join(dir, "b.sock")
	admitPath := filepath.Join(dir, "admit.sock")
	if len(socketPath) >= 100 || len(admitPath) >= 100 {
		t.Fatalf("temporary socket path is too long for Darwin: %q or %q", socketPath, admitPath)
	}
	admitListener, err := net.ListenUnix("unix", &net.UnixAddr{Name: admitPath, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer admitListener.Close()
	if err := os.Chmod(admitPath, 0o600); err != nil {
		t.Fatal(err)
	}

	var hostRequests, engineerRequests atomic.Int32
	hostCaller := contracts.AuthenticatedCaller{PrincipalId: "host-agent", ProjectId: "project-a", Role: contracts.CallerRoleAgent}
	engineerCaller := contracts.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	handlers := broker.UnixHandlers{
		AgentDispatch: func(_ context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			hostRequests.Add(1)
			if caller != hostCaller || !bytes.Equal(payload, []byte(darwinIPCAuthPayload)) {
				return nil, errors.New("agent handler received untrusted identity or changed payload")
			}
			return json.RawMessage(`{"route":"agent"}`), nil
		},
		EngineerReview: func(_ context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			engineerRequests.Add(1)
			if caller != engineerCaller || !bytes.Equal(payload, []byte(darwinIPCAuthPayload)) {
				return nil, errors.New("engineer handler received untrusted identity or changed payload")
			}
			return json.RawMessage(`{"route":"engineer"}`), nil
		},
	}

	serverCtx, stopServer := context.WithCancel(ctx)
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- broker.ServeUnix(serverCtx, socketPath, resolver.Resolve, handlers)
	}()
	defer func() {
		stopServer()
		select {
		case err := <-serverDone:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("Unix broker stopped with error: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("Unix broker did not stop after cancellation")
		}
	}()
	waitForSocket(t, ctx, socketPath)
	checkSocketProtection(t, dir, socketPath)

	runAdmittedDarwinIPCAuthPeer(t, ctx, image, admitListener, resolver, socketPath, "host-agent", contracts.CallerRoleAgent, []darwinIPCAuthCase{
		{Channel: ipcAgentDispatch, Allowed: true, Reply: `{"route":"agent"}`},
		{Channel: ipcEngineerReview, Allowed: false},
	})
	if gotHost, gotEngineer := hostRequests.Load(), engineerRequests.Load(); gotHost != 1 || gotEngineer != 0 {
		t.Fatalf("host process dispatched %d agent and %d engineer requests, want 1 and 0", gotHost, gotEngineer)
	}

	runAdmittedDarwinIPCAuthPeer(t, ctx, image, admitListener, resolver, socketPath, "engineer", contracts.CallerRoleEngineer, []darwinIPCAuthCase{
		{Channel: ipcEngineerReview, Allowed: true, Reply: `{"route":"engineer"}`},
		{Channel: ipcAgentDispatch, Allowed: false},
	})
	if gotHost, gotEngineer := hostRequests.Load(), engineerRequests.Load(); gotHost != 1 || gotEngineer != 1 {
		t.Fatalf("authorized processes dispatched %d agent and %d engineer requests, want 1 and 1", gotHost, gotEngineer)
	}

	runUnadmittedDarwinIPCAuthPeer(t, image, socketPath, []darwinIPCAuthCase{{Channel: ipcAgentDispatch, Allowed: false}})
	if gotHost, gotEngineer := hostRequests.Load(), engineerRequests.Load(); gotHost != 1 || gotEngineer != 1 {
		t.Fatalf("unadmitted process dispatched a handler: got %d agent and %d engineer requests", gotHost, gotEngineer)
	}
	runSandboxedDarwinIPCWorker(t, ctx, image, dir, socketPath)
	if gotHost, gotEngineer := hostRequests.Load(), engineerRequests.Load(); gotHost != 1 || gotEngineer != 1 {
		t.Fatalf("sandboxed worker dispatched a handler: got %d agent and %d engineer requests", gotHost, gotEngineer)
	}

}

func runSandboxedDarwinIPCWorker(t *testing.T, ctx context.Context, image, project, socket string) {
	t.Helper()
	scratch := privateWorkerScratch(t)
	protected := filepath.Join(project, "protected-project-file")
	if err := os.WriteFile(protected, []byte("unchanged"), 0o600); err != nil {
		t.Fatal(err)
	}
	grant, err := broker.NewWorkerScratchGrant(scratch, project)
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(scratch, "observed")
	pin := sha256Hex(contents)
	var output bytes.Buffer
	worker, err := broker.StartWorker(ctx, broker.WorkerLaunch{
		Executable: image, SHA256: pin, Grant: grant,
		Args:   []string{"-test.run=^TestNativeWorkerFixture$", "--", "scope", marker, protected, socket},
		Stdout: &output, Stderr: &output,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := worker.Wait(); err != nil {
		t.Fatalf("worker passed to active protected route: %v\n%s", err, output.String())
	}
	observed, err := os.ReadFile(marker)
	if err != nil || string(observed) != fmt.Sprintf("%d %s", worker.PID(), pin) {
		t.Fatalf("worker observation %q, %v", observed, err)
	}
	if data, err := os.ReadFile(protected); err != nil || string(data) != "unchanged" {
		t.Fatalf("protected project file changed: %q, %v", data, err)
	}
	t.Log("macOS denied the scoped worker at the same protected socket that admitted host and engineer controls")
}

func TestDarwinUnixPeerAuthenticationHelper(t *testing.T) {
	if os.Getenv(darwinIPCAuthProbeEnv) != "1" {
		return
	}
	admitPath := os.Getenv(darwinIPCAuthAdmitEnv)
	if admitPath != "" {
		conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: admitPath, Net: "unix"})
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.Write([]byte{1}); err != nil {
			t.Fatal(err)
		}
		if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		var ack [1]byte
		if _, err := io.ReadFull(conn, ack[:]); err != nil || ack[0] != 1 {
			t.Fatalf("broker did not admit peer: ack=%v err=%v", ack, err)
		}
	}

	var cases []darwinIPCAuthCase
	if err := json.Unmarshal([]byte(os.Getenv(darwinIPCAuthCasesEnv)), &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: os.Getenv(darwinIPCAuthPathEnv), Net: "unix"})
		if err != nil {
			t.Fatal(err)
		}
		if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			_ = conn.Close()
			t.Fatal(err)
		}
		if err := json.NewEncoder(conn).Encode(darwinIPCAuthRequest{Channel: tc.Channel, Payload: json.RawMessage(darwinIPCAuthPayload)}); err != nil {
			_ = conn.Close()
			t.Fatal(err)
		}
		var reply darwinIPCAuthReply
		decodeErr := json.NewDecoder(conn).Decode(&reply)
		_ = conn.Close()
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		if (reply.Error == "") != tc.Allowed {
			t.Fatalf("%s allowed=%v, reply=%+v", tc.Channel, tc.Allowed, reply)
		}
		if tc.Allowed && string(reply.Payload) != tc.Reply {
			t.Fatalf("%s reply=%s, want %s", tc.Channel, reply.Payload, tc.Reply)
		}
	}
}

func runAdmittedDarwinIPCAuthPeer(t *testing.T, ctx context.Context, image string, listener *net.UnixListener, resolver *broker.DarwinUnixPeerResolver, socketPath, principalID string, role contracts.CallerRole, cases []darwinIPCAuthCase) {
	t.Helper()
	cmd := darwinIPCAuthPeerCommand(t, image, socketPath, listener.Addr().String(), cases)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = listener.SetDeadline(time.Now().Add(3 * time.Second))
	conn, err := listener.AcceptUnix()
	if err != nil {
		killAndWaitDarwinIPCAuthPeer(cmd)
		t.Fatalf("accept provisioning connection: %v", err)
	}
	_ = listener.SetDeadline(time.Time{})
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	var ready [1]byte
	if _, err := io.ReadFull(conn, ready[:]); err != nil || ready[0] != 1 {
		killAndWaitDarwinIPCAuthPeer(cmd)
		t.Fatalf("read provisioning readiness: byte=%v err=%v", ready, err)
	}
	peerPID, err := darwinIPCAuthPeerPID(conn)
	if err != nil || peerPID != cmd.Process.Pid {
		killAndWaitDarwinIPCAuthPeer(cmd)
		t.Fatalf("provisioning peer PID=%d, launched PID=%d, err=%v", peerPID, cmd.Process.Pid, err)
	}
	t.Logf("provisioning peer for %s has kernel PID %d", role, peerPID)
	if err := resolver.Admit(ctx, conn, principalID, role); err != nil {
		killAndWaitDarwinIPCAuthPeer(cmd)
		t.Fatalf("admit provisioned %s process: %v", role, err)
	}
	if _, err := conn.Write([]byte{1}); err != nil {
		killAndWaitDarwinIPCAuthPeer(cmd)
		t.Fatalf("acknowledge provisioning: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("%s peer failed: %v\n%s", role, err, output.String())
	}
}

func darwinIPCAuthPeerPID(conn *net.UnixConn) (int, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var pid int
	var socketErr error
	controlErr := raw.Control(func(fd uintptr) {
		pid, socketErr = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	})
	if controlErr != nil {
		return 0, controlErr
	}
	if socketErr != nil {
		return 0, socketErr
	}
	return pid, nil
}

func killAndWaitDarwinIPCAuthPeer(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

func runUnadmittedDarwinIPCAuthPeer(t *testing.T, image, socketPath string, cases []darwinIPCAuthCase) {
	t.Helper()
	cmd := darwinIPCAuthPeerCommand(t, image, socketPath, "", cases)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("unadmitted peer failed: %v\n%s", err, output)
	}
	t.Log("same-image process without an admitted audit token was denied")
}

func darwinIPCAuthPeerCommand(t *testing.T, image, socketPath, admitPath string, cases []darwinIPCAuthCase) *exec.Cmd {
	t.Helper()
	encoded, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(image, "-test.run=^TestDarwinUnixPeerAuthenticationHelper$")
	cmd.Env = append(os.Environ(),
		darwinIPCAuthProbeEnv+"=1",
		darwinIPCAuthPathEnv+"="+socketPath,
		darwinIPCAuthAdmitEnv+"="+admitPath,
		darwinIPCAuthCasesEnv+"="+string(encoded),
	)
	return cmd
}

func copyDarwinIPCAuthTestImage(source, destination string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(destination, data, 0o700)
}

func signDarwinIPCAuthTestImage(path string) error {
	return exec.Command("/usr/bin/codesign", "--force", "--sign", "-", "-i", "com.syseng.native-ipc-test", path).Run()
}

func darwinIPCAuthTestImageHash(path string) (string, error) {
	output, err := exec.Command("/usr/bin/codesign", "--display", "--verbose=4", path).CombinedOutput()
	if err != nil {
		return "", err
	}
	match := regexp.MustCompile(`(?m)^CDHash=([[:xdigit:]]{40})$`).FindSubmatch(output)
	if len(match) != 2 {
		return "", errors.New("codesign did not report a SHA-1 CodeDirectory hash")
	}
	return strings.ToLower(string(match[1])), nil
}
