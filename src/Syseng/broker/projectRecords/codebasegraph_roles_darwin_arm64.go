//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"encoding/hex"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"golang.org/x/sys/unix"
)

// The role images and directories are installed independently of the handoff.
// A launch never takes an identity, inventory path or authority from argv.
func (fs n1AuthorityFiles) installedRoles() ([3]n1RoleFile, error) {
	if !excludedN1Directory(fs.controller) {
		return [3]n1RoleFile{}, errInstallation
	}
	return fs.publicRoles()
}
func (fs n1AuthorityFiles) publicRoles() ([3]n1RoleFile, error) {
	var hashes [3]n1RoleFile
	if !excludedN1Directory(fs.authority) {
		return hashes, errInstallation
	}
	for _, parent := range []string{"/", "/private", "/private/var", "/private/var/db", fs.install} {
		if _, err := n1Directory(parent, 0, 0, 0755); err != nil {
			return hashes, errInstallation
		}
	}
	for i, name := range []string{"installer", "controller", "engineer"} {
		file := filepath.Join(fs.install, name)
		var st unix.Stat_t
		if unix.Lstat(file, &st) != nil || st.Mode != unix.S_IFREG|0555 || st.Uid != 0 || st.Gid != 0 || st.Nlink != 1 || !noManagedACL(file) {
			return hashes, errInstallation
		}
		identity, err := n1RoleIdentity(file, 0)
		if err != nil {
			return hashes, err
		}
		hashes[i] = identity
	}
	if hashes[0].Hash == hashes[1].Hash || hashes[0].Hash == hashes[2].Hash || hashes[1].Hash == hashes[2].Hash {
		return hashes, errInstallation
	}
	return hashes, nil
}

func (fs n1AuthorityFiles) role(pid, uid int, name string, hash string) (first.PilotProcess, error) {
	process, err := first.PilotProcessIdentity(pid, uid, uid)
	if err != nil || process.Path != filepath.Join(fs.install, name) || process.CodeHash != hash {
		return first.PilotProcess{}, errInstallation
	}
	return process, nil
}

func (fs n1AuthorityFiles) pinLaunch(parent, child int) (func() bool, error) {
	hashes, err := fs.installedRoles()
	if err != nil {
		return nil, err
	}
	installer, err := fs.role(parent, 0, "installer", hashes[0].Hash)
	if err != nil {
		return nil, err
	}
	controller, err := fs.role(child, 462, "controller", hashes[1].Hash)
	if err != nil {
		return nil, err
	}
	return func() bool {
		images, e := fs.installedRoles()
		if e != nil || images != hashes {
			return false
		}
		p, e := fs.role(parent, 0, "installer", hashes[0].Hash)
		if e != nil || p != installer {
			return false
		}
		q, e := fs.role(child, 462, "controller", hashes[1].Hash)
		return e == nil && q == controller
	}, nil
}

func (fs n1AuthorityFiles) inventory() ([]byte, error) {
	if _, err := n1Directory(fs.controller, 462, 462, 0700); err != nil {
		return nil, err
	}
	raw, err := readN1File(filepath.Join(fs.controller, "expected.json"), 462, 462, 0600)
	if err != nil || draftDigest(raw) != pilotInventory {
		return nil, errInstallation
	}
	return raw, nil
}

// SuperviseN1Enrollment runs only in the one-shot installer, after directly
// launching the controller. Its inherited descriptor is not a peer credential.
func SuperviseN1Enrollment(ctx context.Context, pipe *net.UnixConn, child int) (*N1InstallGrant, error) {
	if ctx == nil || ctx.Err() != nil || pipe == nil || os.Geteuid() != 0 || os.Getegid() != 0 {
		return nil, errInstallation
	}
	fs := installedN1Files()
	live, err := fs.pinLaunch(os.Getpid(), child)
	if err != nil {
		return nil, err
	}
	inventory, err := fs.inventory()
	if err != nil {
		return nil, err
	}
	if err = bindN1Lifetime(ctx, pipe); err != nil {
		return nil, err
	}
	restart, err := N1RestartMode()
	if err != nil {
		return nil, err
	}
	if !restart {
		if err = fs.supervise(ctx, pipe, inventory, live); err != nil {
			return nil, err
		}
	}
	h := n1Handoff{pipe, ctx, live}
	c, err := fs.readCurrent(inventory)
	if err != nil || !h.active() {
		return nil, errInstallation
	}
	current := func() bool { return h.active() && fs.verifySupplied(c, inventory) == nil }
	return &N1InstallGrant{restart: restart, controller: h, requested: new(atomic.Bool), bound: new(atomic.Pointer[N1Launch]), used: new(atomic.Bool), child: child, receipt: c.Anchor.TransitionDigest, current: current}, nil
}

func bindN1Lifetime(ctx context.Context, pipe *net.UnixConn) error {
	deadline, ok := ctx.Deadline()
	if !ok || pipe.SetDeadline(deadline) != nil {
		return errInstallation
	}
	context.AfterFunc(ctx, func() { pipe.Close() })
	return nil
}

// AcceptN1Commission has no ordinary-start or request-based fallback.
func AcceptN1Commission(ctx context.Context) (*N1Commission, error) {
	h, err := n1ControllerPipe(ctx)
	if err != nil {
		return nil, err
	}
	pipe, live := h.conn, h.present
	fs := installedN1Files()
	inv, err := fs.inventory()
	if err != nil {
		pipe.Close()
		return nil, err
	}
	result, err := fs.commission(ctx, pipe, inv, live)
	if err != nil {
		pipe.Close()
		return nil, err
	}
	return result, nil
}

// CurrentN1Receipt is a read-only startup operation. It never opens the issuer key.
func CurrentN1Receipt(ctx context.Context) ([32]byte, error) {
	var receipt [32]byte
	if ctx == nil || ctx.Err() != nil || os.Geteuid() != 462 || os.Getegid() != 462 {
		return receipt, errInstallation
	}
	fs := installedN1Files()
	inv, err := fs.inventory()
	if err != nil {
		return receipt, err
	}
	c, err := fs.readCurrent(inv)
	if err != nil || ctx.Err() != nil {
		return receipt, errInstallation
	}
	raw, err := hex.DecodeString(c.Anchor.TransitionDigest)
	if err != nil || len(raw) != 32 {
		return receipt, errInstallation
	}
	return [32]byte(raw), nil
}

// CheckN1Installer verifies the fixed root peer before decoding setup input.
// The inherited descriptor and the PID alone cannot grant initialization.
func CheckN1Installer(conn *net.UnixConn) error {
	if conn == nil {
		return errInstallation
	}
	fs := installedN1Files()
	roles, err := fs.publicRoles()
	if err != nil {
		return err
	}
	_, err = fs.role(n1RootPID(conn), 0, "installer", roles[0].Hash)
	return err
}

func (g *N1InstallGrant) Inventory() ([]byte, error) {
	if g == nil || g.current == nil || g.used == nil || g.used.Load() || os.Geteuid() != 0 || !g.current() {
		return nil, errInstallation
	}
	inv, err := installedN1Files().inventory()
	if err != nil || draftDigest(inv) != pilotInventory {
		return nil, errInstallation
	}
	return inv, nil
}

func CheckN1Setup(jobDigest string) error {
	fs := installedN1Files()
	restart, err := N1RestartMode()
	if err != nil || os.Geteuid() != 0 || os.Getegid() != 0 || jobDigest == "" || (!restart && !fs.unused()) {
		return errInstallation
	}
	if _, err := n1Directory(filepath.Join(fs.install, "admin"), 0, 0, 0700); err != nil {
		return err
	}
	if err := CheckN1JobImage(jobDigest); err != nil {
		return err
	}
	if _, err := fs.installedRoles(); err != nil {
		return err
	}
	if _, err := fs.storagePins(); err != nil {
		return err
	}
	if restart {
		inv, e := fs.inventory()
		if e != nil {
			return e
		}
		_, e = fs.readCurrent(inv)
		return e
	}
	for _, name := range []string{"records", "journal", "activation"} {
		entries, e := os.ReadDir(filepath.Join(pilotRoot, name))
		if e != nil || len(entries) != 0 {
			return errInstallation
		}
	}
	return nil
}

func CheckN1JobImage(digest string) error {
	if os.Geteuid() != 0 || os.Getegid() != 0 || digest == "" {
		return errInstallation
	}
	data, err := readN1File(filepath.Join(installedN1Files().install, "job.plist"), 0, 0, 0444)
	if err != nil || draftDigest(data) != digest {
		return errInstallation
	}
	return nil
}

func n1ControllerPipe(ctx context.Context) (n1Handoff, error) {
	if ctx == nil || ctx.Err() != nil || os.Geteuid() != 462 || os.Getegid() != 462 {
		return n1Handoff{}, errInstallation
	}
	fs := installedN1Files()
	live, err := fs.pinLaunch(os.Getppid(), os.Getpid())
	if err != nil {
		return n1Handoff{}, err
	}
	unix.CloseOnExec(3)
	f := os.NewFile(3, "installer")
	if f == nil {
		return n1Handoff{}, errInstallation
	}
	socket, err := net.FileConn(f)
	f.Close()
	if err != nil {
		return n1Handoff{}, errInstallation
	}
	pipe, ok := socket.(*net.UnixConn)
	if !ok || bindN1Lifetime(ctx, pipe) != nil {
		socket.Close()
		return n1Handoff{}, errInstallation
	}
	return n1Handoff{pipe, ctx, live}, nil
}
