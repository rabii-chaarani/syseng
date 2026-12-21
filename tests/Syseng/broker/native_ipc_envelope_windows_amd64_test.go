package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

func TestWindowsPipeRejectsAmbiguousEnvelopes(t *testing.T) {
	for name, request := range map[string]string{
		"unexpected identity": `{"channel":"agent.dispatch","payload":{},"caller":"engineer"}`,
		"duplicate channel":   `{"channel":"engineer.workflow","channel":"agent.dispatch","payload":{}}`,
		"duplicate payload":   `{"channel":"agent.dispatch","payload":false,"payload":{}}`,
		"case alias":          `{"Channel":"agent.dispatch","payload":{}}`,
		"null payload":        `{"channel":"agent.dispatch","payload":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			cfg := pipeProfile(t)
			var dispatched atomic.Bool
			_, done := servePipe(t, cfg, func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
				dispatched.Store(true)
				return json.RawMessage("{}"), nil
			})
			path, err := windows.UTF16PtrFromString(`\\.\pipe\` + cfg.Name)
			if err != nil {
				t.Fatal(err)
			}
			h, err := windows.CreateFile(path, windows.FILE_READ_DATA|windows.FILE_WRITE_DATA|windows.FILE_READ_ATTRIBUTES|windows.SYNCHRONIZE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
			if err != nil {
				t.Fatal(err)
			}
			pipe := os.NewFile(uintptr(h), cfg.Name)
			defer pipe.Close()
			if err := pipe.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(pipe, request+"\n"); err != nil {
				t.Fatal(err)
			}
			var b [1]byte
			n, readErr := pipe.Read(b[:])
			pipe.Close()
			err = awaitPipe(t, done)
			if n != 0 || !errors.Is(readErr, io.EOF) || err == nil || dispatched.Load() {
				t.Fatalf("malformed envelope delivered: dispatch=%v read=%d,%v server=%v", dispatched.Load(), n, readErr, err)
			}
		})
	}
}
