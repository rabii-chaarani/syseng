package modeladapter

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
)

// The historical R3 harness launches only this test binary. Exercise the
// production Job and token path with the fixture's own expected digest.
func run(ctx context.Context, dir, executable string, args ...string) ([]byte, []byte, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return nil, nil, err
	}
	return runPinnedWindowsWorker(ctx, dir, executable, fmt.Sprintf("%x", sha256.Sum256(data)), args...)
}
