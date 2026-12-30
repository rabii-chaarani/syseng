package mcpRelay_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	hostprofile "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
)

type frameRead struct {
	frame string
	err   error
}

type responseThenEOFReader struct {
	response chan []byte
	sent     chan struct{}
	closed   chan struct{}
	once     sync.Once
}

func (r *responseThenEOFReader) Read(p []byte) (int, error) {
	select {
	case frame := <-r.response:
		close(r.sent)
		return copy(p, frame), io.EOF
	case <-r.closed:
		return 0, io.ErrClosedPipe
	}
}

type drainGateContext struct {
	context.Context
	hostEOF chan struct{}
	armed   chan struct{}
	release chan struct{}
	once    sync.Once
}

func (c *drainGateContext) Done() <-chan struct{} {
	select {
	case <-c.hostEOF:
		c.once.Do(func() {
			close(c.armed)
			select {
			case <-c.release:
			case <-c.Context.Done():
			}
		})
	default:
	}
	return c.Context.Done()
}

func (r *responseThenEOFReader) Close() error {
	r.once.Do(func() { close(r.closed) })
	return nil
}

func startRawRelayWithAdapterInputContext(t *testing.T, observer hostprofile.MCPToolCallObserver, adapterInput io.ReadCloser, ctx context.Context, cancel context.CancelFunc, hostInputEOF chan struct{}) *rawRelay {
	t.Helper()
	hostRead, hostWriter := io.Pipe()
	hostReader, hostOut := io.Pipe()
	adapterReader, adapterOut := io.Pipe()
	h := &rawRelay{
		hostWriter: hostWriter, hostReader: bufio.NewReader(hostReader),
		adapterReader: bufio.NewReader(adapterReader),
		hostIn:        &capturedReadCloser{r: hostRead, c: hostRead, onEOF: hostInputEOF},
		hostOut:       &capturedWriteCloser{w: hostOut, c: hostOut},
		adapterIn:     &capturedReadCloser{r: adapterInput, c: adapterInput},
		adapterOut:    &capturedWriteCloser{w: adapterOut, c: adapterOut},
		done:          make(chan error, 1), cancel: cancel, hostInputEOF: hostInputEOF,
	}
	go func() {
		h.done <- hostprofile.RelayMCP(ctx, h.hostIn, h.hostOut, h.adapterIn, h.adapterOut, observer)
		close(h.done)
	}()
	t.Cleanup(func() {
		cancel()
		_ = hostWriter.Close()
		_ = hostReader.Close()
		_ = adapterReader.Close()
		select {
		case <-h.done:
		case <-time.After(2 * time.Second):
			t.Errorf("controlled relay did not stop during cleanup")
		}
	})
	return h
}

func TestMCPRelayDropsMalformedCancellationWithoutRetiringPendingCall(t *testing.T) {
	for _, tc := range []struct {
		name  string
		frame string
	}{
		{name: "fractional request ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1.5}}` + "\n"},
		{name: "decimal integer spelling", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1.0}}` + "\n"},
		{name: "exponent integer spelling", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1e0}}` + "\n"},
		{name: "overflowing request ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":9223372036854775808}}` + "\n"},
		{name: "null request ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":null}}` + "\n"},
		{name: "missing request ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{}}` + "\n"},
		{name: "non-object params", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":"bad"}` + "\n"},
		{name: "invalid reason for active ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"keep","reason":7}}` + "\n"},
		{name: "non-object metadata for active ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"keep","_meta":7}}` + "\n"},
		{name: "null metadata for active ID", frame: `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"keep","_meta":null}}` + "\n"},
		{name: "request-shaped cancellation", frame: `{"jsonrpc":"2.0","id":99,"method":"notifications/cancelled","params":{"requestId":"keep"}}` + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			started := make(chan struct{}, 1)
			finished := make(chan struct{}, 1)
			canceled := make(chan error, 1)
			release := make(chan struct{})
			observer := func(callCtx context.Context, call hostprofile.MCPToolCallObservation) error {
				if call.RequestID.Raw() != "keep" {
					return nil
				}
				started <- struct{}{}
				select {
				case <-release:
					finished <- struct{}{}
				case <-callCtx.Done():
					canceled <- context.Cause(callCtx)
				}
				return callCtx.Err()
			}
			h := startRawRelay(t, observer)
			request := `{"jsonrpc":"2.0","id":"keep","method":"tools/call","params":{"name":"echo","arguments":{"value":"held"}}}` + "\n"
			if err := h.sendHost(request); err != nil {
				t.Fatal(err)
			}
			if got, err := h.readAdapter(); err != nil || got != request {
				t.Fatalf("pending call forward = %q, error = %v", got, err)
			}
			waitSignal(t, ctx, started)
			forwarded := make(chan frameRead, 1)
			go func() {
				frame, err := h.readAdapter()
				forwarded <- frameRead{frame: frame, err: err}
			}()
			if err := h.sendHost(tc.frame); err != nil {
				t.Fatalf("write malformed cancellation: %v", err)
			}
			select {
			case got := <-forwarded:
				if got.frame != "" || got.err != nil {
					t.Fatalf("malformed cancellation was forwarded or ended the session: frame=%q error=%v", got.frame, got.err)
				}
			case err := <-h.done:
				t.Fatalf("malformed cancellation ended the relay: %v", err)
			case <-time.After(20 * time.Millisecond):
			}
			select {
			case cause := <-canceled:
				t.Fatalf("malformed cancellation retired pending call with cause %v", cause)
			case err := <-h.done:
				t.Fatalf("relay ended before valid pending reply: %v", err)
			case <-time.After(20 * time.Millisecond):
			}

			reply := `{"jsonrpc":"2.0","id":"keep","result":{"ok":true}}` + "\n"
			if err := h.sendAdapter(reply); err != nil {
				t.Fatalf("valid pending reply after ignored cancel: %v", err)
			}
			if got, err := h.readHost(); err != nil || got != reply {
				t.Fatalf("valid pending reply = %q, error = %v", got, err)
			}
			select {
			case cause := <-canceled:
				t.Fatalf("ordinary reply canceled pending observation: %v", cause)
			default:
			}
			close(release)
			waitSignal(t, ctx, finished)
			if err := h.closeHostInput(); err != nil {
				t.Fatal(err)
			}
			waitSignal(t, ctx, h.hostInputEOF)
			if err := h.closeAdapterInput(); err != nil {
				t.Fatal(err)
			}
			if got := waitSignal(t, ctx, forwarded); got.frame != "" || got.err != io.EOF {
				t.Fatalf("adapter input after host EOF = %q, error = %v", got.frame, got.err)
			}
			if err := waitSignal(t, ctx, h.done); err != nil {
				t.Fatalf("relay after pending reply and EOF = %v", err)
			}
			if got, want := h.adapterOut.bytes(), []byte(request); !bytes.Equal(got, want) {
				t.Fatalf("dropped cancellation changed host stream: %q, want %q", got, want)
			}
		})
	}
}

func TestMCPRelayRejectsMalformedResponsesBeforeSettlingEOFDrain(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response string
	}{
		{name: "missing result and error", response: `{"jsonrpc":"2.0","id":"pending"}` + "\n"},
		{name: "both result and error", response: `{"jsonrpc":"2.0","id":"pending","result":{},"error":{"code":-32603,"message":"conflict"}}` + "\n"},
		{name: "null error", response: `{"jsonrpc":"2.0","id":"pending","error":null}` + "\n"},
		{name: "non-object result", response: `{"jsonrpc":"2.0","id":"pending","result":"bad"}` + "\n"},
		{name: "null result", response: `{"jsonrpc":"2.0","id":"pending","result":null}` + "\n"},
		{name: "missing error code", response: `{"jsonrpc":"2.0","id":"pending","error":{"message":"bad"}}` + "\n"},
		{name: "missing error message", response: `{"jsonrpc":"2.0","id":"pending","error":{"code":-32603}}` + "\n"},
		{name: "non-integer error code", response: `{"jsonrpc":"2.0","id":"pending","error":{"code":1.5,"message":"bad"}}` + "\n"},
		{name: "non-string error message", response: `{"jsonrpc":"2.0","id":"pending","error":{"code":-32603,"message":7}}` + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			h := startRawRelay(t, func(context.Context, hostprofile.MCPToolCallObservation) error { return nil })
			h.hostOut.w = &bytes.Buffer{}
			request := `{"jsonrpc":"2.0","id":"pending","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"
			if err := h.sendHost(request); err != nil {
				t.Fatal(err)
			}
			if got, err := h.readAdapter(); err != nil || got != request {
				t.Fatalf("pending call forward = %q, error = %v", got, err)
			}
			if err := h.closeHostInput(); err != nil {
				t.Fatal(err)
			}
			waitSignal(t, ctx, h.hostInputEOF)
			time.Sleep(time.Millisecond)
			if err := h.sendAdapter(tc.response); err != nil && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("write malformed response: %v", err)
			}
			_ = h.closeAdapterInput()
			select {
			case err := <-h.done:
				if err == nil {
					t.Fatal("relay accepted malformed response and settled pending ID")
				}
			case <-ctx.Done():
				t.Fatalf("relay did not reject malformed response: %v", ctx.Err())
			}
			if got := h.hostOut.bytes(); len(got) != 0 {
				t.Fatalf("malformed response reached host: %q", got)
			}
		})
	}
}

func TestMCPRelayRejectsPartialAdapterFrameAfterEOFDrain(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	h := startRawRelay(t, func(context.Context, hostprofile.MCPToolCallObservation) error { return nil })
	h.hostOut.w = &bytes.Buffer{}
	request := `{"jsonrpc":"2.0","id":"drain","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"
	if err := h.sendHost(request); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != request {
		t.Fatalf("pending call forward = %q, error = %v", got, err)
	}
	if err := h.closeHostInput(); err != nil {
		t.Fatal(err)
	}
	waitSignal(t, ctx, h.hostInputEOF)
	time.Sleep(time.Millisecond)
	reply := `{"jsonrpc":"2.0","id":"drain","result":{"ok":true}}` + "\n"
	if err := h.sendAdapter(reply); err != nil {
		t.Fatal(err)
	}
	partial := `{"jsonrpc":"2.0","id":"tail"}`
	if _, err := io.WriteString(h.adapterWriter, partial); err != nil {
		t.Fatal(err)
	}
	if err := h.closeAdapterInput(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("relay treated a partial adapter frame as clean EOF")
		}
	case <-ctx.Done():
		t.Fatalf("relay did not stop after partial adapter frame: %v", ctx.Err())
	}
	if got, want := h.hostOut.bytes(), []byte(reply); !bytes.Equal(got, want) {
		t.Fatalf("host output = %q, want only valid final response %q", got, want)
	}
}

func TestMCPRelaySettlesFinalResponseWithImmediateAdapterEOF(t *testing.T) {
	oldProcs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldProcs)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for i := 0; i < 100; i++ {
		baseCtx, cancelBase := context.WithTimeout(context.Background(), 5*time.Second)
		hostEOF := make(chan struct{})
		gate := &drainGateContext{Context: baseCtx, hostEOF: hostEOF, armed: make(chan struct{}), release: make(chan struct{})}
		adapterInput := &responseThenEOFReader{response: make(chan []byte, 1), sent: make(chan struct{}), closed: make(chan struct{})}
		h := startRawRelayWithAdapterInputContext(t, func(context.Context, hostprofile.MCPToolCallObservation) error { return nil }, adapterInput, gate, cancelBase, hostEOF)
		h.hostOut.w = &bytes.Buffer{}
		id := fmt.Sprintf("final-%d", i)
		request := `{"jsonrpc":"2.0","id":"` + id + `","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"
		if err := h.sendHost(request); err != nil {
			t.Fatal(err)
		}
		if got, err := h.readAdapter(); err != nil || got != request {
			t.Fatalf("iteration %d: pending call forward = %q, error = %v", i, got, err)
		}
		if err := h.closeHostInput(); err != nil {
			t.Fatal(err)
		}
		waitSignal(t, ctx, gate.armed)
		reply := `{"jsonrpc":"2.0","id":"` + id + `","result":{"ok":true}}` + "\n"
		adapterInput.response <- []byte(reply)
		waitSignal(t, ctx, adapterInput.sent)
		time.Sleep(time.Millisecond)
		close(gate.release)
		if err := waitSignal(t, ctx, h.done); err != nil {
			t.Fatalf("iteration %d: clean final reply plus EOF returned %v", i, err)
		}
		if got, want := h.hostOut.bytes(), []byte(reply); !bytes.Equal(got, want) {
			t.Fatalf("iteration %d: host output = %q, want %q", i, got, want)
		}
	}
}

func TestMCPRelayTreatsAdapterEOFAsUnexpectedWhileHostRemainsOpen(t *testing.T) {
	h := startRawRelay(t, func(context.Context, hostprofile.MCPToolCallObservation) error { return nil })
	if err := h.closeAdapterInput(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("adapter EOF with an open host input ended cleanly")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("adapter EOF did not terminate the relay")
	}
}

func TestMCPRelayPrefersQueuedHostErrorOverSimultaneousAdapterEOF(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctxBase, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for range 20 {
			hostRead := make(chan struct{})
			adapterRead := make(chan struct{})
			gateEntered := make(chan struct{})
			ctx := &simultaneousDoneContext{Context: ctxBase, hostRead: hostRead, adapterRead: adapterRead, gateEntered: gateEntered}
			hostFrame := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}` + "\n"
			hostReader := &signaledReader{reader: strings.NewReader(hostFrame), closed: io.NopCloser(strings.NewReader("")), read: hostRead}
			adapterReader := &signaledReader{reader: strings.NewReader(""), closed: io.NopCloser(strings.NewReader("")), read: adapterRead}
			result := make(chan error, 1)
			go func() {
				result <- hostprofile.RelayMCP(ctx, hostReader, &memoryWriteCloser{}, adapterReader, &memoryWriteCloser{}, func(context.Context, hostprofile.MCPToolCallObservation) error { return nil })
			}()
			waitSignal(t, ctxBase, gateEntered)
			err := waitSignal(t, ctxBase, result)
			if err == nil || !strings.Contains(err.Error(), "invalid host MCP frame") {
				t.Fatalf("simultaneous terminal error = %v, want host frame error", err)
			}
		}
	})
}

type signaledReader struct {
	reader io.Reader
	closed io.Closer
	read   chan struct{}
	once   sync.Once
}

func (r *signaledReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 || err != nil {
		r.once.Do(func() { close(r.read) })
	}
	return n, err
}

func (r *signaledReader) Close() error { return r.closed.Close() }

type simultaneousDoneContext struct {
	context.Context
	hostRead    <-chan struct{}
	adapterRead <-chan struct{}
	gateEntered chan struct{}
	calls       int
	mu          sync.Mutex
}

func (c *simultaneousDoneContext) Done() <-chan struct{} {
	c.mu.Lock()
	c.calls++
	call := c.calls
	c.mu.Unlock()
	if call == 3 {
		close(c.gateEntered)
		<-c.hostRead
		<-c.adapterRead
		// Both finite readers must finish their pumps before the coordinator selects.
		synctest.Wait()
	}
	return c.Context.Done()
}

type memoryWriteCloser struct {
	mu     sync.Mutex
	buffer bytes.Buffer
	closed bool
}

func (w *memoryWriteCloser) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, io.ErrClosedPipe
	}
	return w.buffer.Write(p)
}

func (w *memoryWriteCloser) Close() error {
	w.mu.Lock()
	w.closed = true
	w.mu.Unlock()
	return nil
}

func (w *memoryWriteCloser) bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return bytes.Clone(w.buffer.Bytes())
}

type cancelOnFirstWrite struct {
	memoryWriteCloser
	cancel   context.CancelFunc
	started  chan struct{}
	released chan struct{}
	once     sync.Once
}

func (w *cancelOnFirstWrite) Write(p []byte) (int, error) {
	first := false
	w.once.Do(func() { first = true })
	n, err := w.memoryWriteCloser.Write(p)
	if first {
		w.cancel()
		close(w.started)
		<-w.released
	}
	return n, err
}

func (w *cancelOnFirstWrite) Close() error {
	err := w.memoryWriteCloser.Close()
	select {
	case <-w.released:
	default:
		close(w.released)
	}
	return err
}

func TestMCPRelayDoesNotAdmitBufferedFramesAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	waitCtx, waitCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer waitCancel()
	input := io.NopCloser(strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"value":"first"}}}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"value":"second"}}}` + "\n"))
	adapterInput, adapterWriter := io.Pipe()
	defer adapterWriter.Close()
	output := &cancelOnFirstWrite{cancel: cancel, started: make(chan struct{}), released: make(chan struct{})}
	observerCalls := make(chan hostprofile.MCPToolCallObservation, 3)
	result := make(chan error, 1)
	go func() {
		result <- hostprofile.RelayMCP(ctx, input, &memoryWriteCloser{}, adapterInput, output, func(_ context.Context, call hostprofile.MCPToolCallObservation) error {
			observerCalls <- call
			return nil
		})
	}()
	waitSignal(t, waitCtx, output.started)
	if err := waitSignal(t, waitCtx, result); !errors.Is(err, context.Canceled) {
		t.Fatalf("relay cancellation returned %v", err)
	}
	if got := output.bytes(); string(got) != `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"value":"first"}}}`+"\n" {
		t.Fatalf("buffered adapter output = %q, want only first frame", got)
	}
	if got := len(observerCalls); got > 1 {
		t.Fatalf("observer calls = %d, queued second frame was admitted", got)
	}
	select {
	case call := <-observerCalls:
		if observedValue(call.Frame) != "first" {
			t.Fatalf("observer received queued frame %q", observedValue(call.Frame))
		}
	default:
	}
}

func TestMCPRelayDoesNotStartPumpsForPreCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	input := io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"))
	adapterInput, adapterWriter := io.Pipe()
	defer adapterWriter.Close()
	output := &memoryWriteCloser{}
	observed := make(chan hostprofile.MCPToolCallObservation, 1)
	err := hostprofile.RelayMCP(ctx, input, &memoryWriteCloser{}, adapterInput, output, func(_ context.Context, call hostprofile.MCPToolCallObservation) error {
		observed <- call
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled relay error = %v, want context.Canceled", err)
	}
	if got := output.bytes(); len(got) != 0 {
		t.Fatalf("pre-canceled relay forwarded %q", got)
	}
	select {
	case call := <-observed:
		t.Fatalf("pre-canceled relay observed call %#v", call)
	default:
	}
}
