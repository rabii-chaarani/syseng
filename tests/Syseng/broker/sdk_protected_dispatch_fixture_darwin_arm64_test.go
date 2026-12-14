//go:build darwin && arm64

package broker_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const sdkDispatchWiringSocket = "SYSENG_TEST_SDK_DISPATCH_WIRING_SOCKET"
const sdkDispatchWiringMode = "SYSENG_TEST_SDK_DISPATCH_WIRING_MODE"

func TestSDKDispatchWiringFixtureChild(t *testing.T) {
	path := os.Getenv(sdkDispatchWiringSocket)
	if path == "" {
		return
	}
	enabled := os.Getenv(sdkDispatchWiringMode) != "disabled"
	var sender *codexadapter.AgentDispatchSender
	if enabled {
		connect := func(ctx context.Context) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", path)
		}
		var err error
		sender, err = codexadapter.NewAgentDispatchSender(connect, encodeDispatchClientFixture, decodeSDKWiringReply)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	err := codexadapter.ServeSourceGenerationMCPWithBroker(context.Background(), enabled, sender)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func decodeSDKWiringReply(_ contracts.AgentCall, payload json.RawMessage) (contracts.WorkflowReply, error) {
	var reply contracts.SourceGenerationReply
	err := json.Unmarshal(payload, &reply)
	return reply, err
}

type fixedSDKWire struct {
	input   io.WriteCloser
	replies <-chan string
}

type fixedSDKMessage struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

func startSDKDispatchWire(t *testing.T, endpoint *codexObservationSocket, mode string, enroll bool) fixedSDKWire {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSDKDispatchWiringFixtureChild$")
	cmd.Env = append(os.Environ(), sdkDispatchWiringSocket+"="+endpoint.path, sdkDispatchWiringMode+"="+mode)
	cmd.Stderr = os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	if enroll {
		endpoint.allowed.Store(pid, fixtureObservedCaller())
	}
	ctx, cancel := context.WithCancel(context.Background())
	replies := make(chan string, 16)
	go func() {
		defer close(replies)
		reader := bufio.NewReader(output)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			select {
			case replies <- line:
			case <-ctx.Done():
				return
			}
		}
	}()
	t.Cleanup(func() {
		endpoint.allowed.Delete(pid)
		defer cancel()
		_ = input.Close()
		timer := time.NewTimer(4 * time.Second)
		defer timer.Stop()
		for {
			select {
			case line, live := <-replies:
				if !live {
					if err := cmd.Wait(); err != nil {
						t.Errorf("native SDK fixture exit: %v", err)
					}
					return
				}
				if strings.Contains(line, "late-wired.go") {
					t.Errorf("SDK emitted canceled files while draining stdout: %q", line)
				}
			case <-timer.C:
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				t.Error("native SDK fixture did not stop")
				return
			}
		}
	})
	wire := fixedSDKWire{input: input, replies: replies}
	wire.write(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"protected-wiring","version":"1"}}}`)
	ready := wire.readToID(t, "1")
	if len(ready.Error) != 0 || !strings.Contains(string(ready.Result), `"protocolVersion":"2025-11-25"`) {
		t.Fatalf("official SDK initialization failed: %s / %s", ready.Result, ready.Error)
	}
	wire.write(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return wire
}

func (wire fixedSDKWire) write(t *testing.T, nativeFrame string) {
	t.Helper()
	if _, err := io.WriteString(wire.input, nativeFrame+"\n"); err != nil {
		t.Fatal(err)
	}
}

func (wire fixedSDKWire) call(t *testing.T, id string, arguments string) {
	t.Helper()
	wire.write(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"method":"tools/call","params":{"name":"syseng_generate_source","arguments":%s,"_meta":{"attemptId":"forged-attempt","caller":{"principalId":"forged"}}}}`, id, arguments))
}

func (wire fixedSDKWire) readToID(t *testing.T, id string) fixedSDKMessage {
	t.Helper()
	timeout := time.NewTimer(4 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case line, live := <-wire.replies:
			if !live || strings.Contains(line, "late-wired.go") {
				t.Fatalf("SDK wire was closed early or published a canceled result: %q", line)
			}
			var msg fixedSDKMessage
			if err := json.Unmarshal([]byte(line), &msg); err != nil {
				t.Fatalf("invalid SDK wire: %s: %v", line, err)
			}
			if string(msg.ID) == id {
				return msg
			}
		case <-timeout.C:
			t.Fatalf("SDK did not reply for %s", id)
		}
	}
}
