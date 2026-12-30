//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"os"
	"path/filepath"
	"time"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

type n1DirPin struct {
	Device int32
	Inode  uint64
}

type n1StorePins struct {
	Lock   first.N1LockID
	Dirs   [3]n1DirPin
	Images [5]n1RoleFile
}

// Only the installer and the dedicated broker can inspect these locations.
// Neither the controller nor the engineer needs traversal into Records.
func (fs n1AuthorityFiles) storagePins() (n1StorePins, error) {
	var out n1StorePins
	id, err := first.InspectN1Lock()
	if err != nil {
		return out, err
	}
	out.Lock = id
	for i, name := range []string{"records", "journal", "activation"} {
		path := filepath.Join(pilotRoot, name)
		st, err := n1Directory(path, 461, 461, 0700)
		if err != nil || st.Dev != id.ParentDev || i != 0 && !excludedN1Directory(path) {
			return out, errInstallation
		}
		out.Dirs[i] = n1DirPin{st.Dev, st.Ino}
	}
	for i, name := range []string{"bootstrap", "broker", "host", "adapter", "bridge"} {
		file, err := n1RoleIdentity(filepath.Join(fs.install, name), 0)
		if err != nil {
			return out, err
		}
		for _, old := range out.Images[:i] {
			if old.Hash == file.Hash {
				return out, errInstallation
			}
		}
		out.Images[i] = file
	}
	return out, nil
}

// Only the independent root registration and lock participate here.
// Activation additionally verifies all roles in readCandidate under this lock.
func (fs n1AuthorityFiles) exclusive(ctx context.Context) (func(), error) {
	p, digest, err := fs.registered()
	if err != nil {
		return nil, err
	}
	release, err := fs.lock(ctx, p.Stores.Lock, true)
	if err != nil {
		return nil, err
	}
	_, now, err := fs.registered()
	if err != nil || now != digest || ctx.Err() != nil {
		release()
		return nil, errInstallation
	}
	return release, nil
}

// The marker is authoritative even when no SQLite file is readable. Never
// wait on SQLite under the exclusive lock; retirement follows publication.
func (fs n1AuthorityFiles) revoke(ctx context.Context) error {
	release, err := fs.exclusive(ctx)
	if err != nil {
		return err
	}
	defer release()
	return publishN1File(filepath.Join(fs.authority, "revoked"), []byte("revoked"), 0444, func() bool { return ctx.Err() == nil })
}

func RevokeN1Installation(ctx context.Context) error {
	if os.Geteuid() != 0 || os.Getegid() != 0 || ctx == nil {
		return errInstallation
	}
	return installedN1Files().revoke(ctx)
}

// WaitRevoked drives teardown only. Every effect checks the root marker
// synchronously under the installation lock, independent of this observer.
func (s *N1Stores) WaitRevoked(ctx context.Context) error {
	if s == nil || s.files.authority == "" || ctx == nil {
		return errInstallation
	}
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	path := filepath.Join(s.files.authority, "revoked")
	for {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			data, e := s.files.readPublic("revoked")
			if e != nil || string(data) != "revoked" {
				return errInstallation
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
