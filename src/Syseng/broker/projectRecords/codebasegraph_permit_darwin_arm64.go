//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

type n1AuthorityFiles struct {
	stores                                             func() (n1StorePins, error)
	lock                                               func(context.Context, first.N1LockID, bool) (func(), error)
	images                                             func() ([3]n1RoleFile, error)
	install, authority, controller                     string
	adminID, adminGroup, controllerID, controllerGroup int
	boot                                               func() (string, error)
}

func n1BootID() (string, error) { return unix.Sysctl("kern.bootsessionuuid") }

func installedN1Files() n1AuthorityFiles {
	fs := n1AuthorityFiles{install: "/private/var/db/syseng-codebasegraph-install",
		authority:    "/private/var/db/syseng-codebasegraph-authority",
		controller:   "/private/var/db/syseng-codebasegraph-controller",
		controllerID: 462, controllerGroup: 462, boot: n1BootID}
	fs.images = fs.installedRoles
	fs.stores = fs.storagePins
	fs.lock = first.LockN1Effect
	return fs
}

const n1PatchDigest = "3208e7e94605be9368e612c06e6e8d28091195b2cf635a938158fcc3efb2b43f"
const n1EntryDigest = "1a455f81f17afc54976ffd388bc3fb238005e5ee294d6f5b083af5d1b146e49f"

type n1PermitRecord struct {
	Stores                                        n1StorePins
	Images                                        [3]n1RoleFile
	EntryDigest, PatchDigest                      string
	ID, Boot, Project, Snapshot, Entry, Inventory string
	Generation                                    uint64
	Device                                        int32
	Inode                                         uint64
	Root                                          ed25519.PublicKey
}

func n1Directory(path string, uid, gid int, mode uint16) (unix.Stat_t, error) {
	var st unix.Stat_t
	if unix.Lstat(path, &st) != nil || int(st.Uid) != uid || int(st.Gid) != gid ||
		st.Mode != unix.S_IFDIR|mode || !noManagedACL(path) {
		return st, errInstallation
	}
	return st, nil
}

func (fs n1AuthorityFiles) ready() (unix.Stat_t, error) {
	if _, err := n1Directory(fs.install, fs.adminID, fs.adminGroup, 0755); err != nil {
		return unix.Stat_t{}, err
	}
	if _, err := os.Lstat(filepath.Join(fs.authority, "revoked")); !os.IsNotExist(err) {
		return unix.Stat_t{}, errInstallation
	}
	return n1Directory(fs.authority, fs.adminID, fs.adminGroup, 0755)
}

func (fs n1AuthorityFiles) createPermit(root ed25519.PublicKey, inventory []byte) error {
	metadata, err := fs.ready()
	if err != nil || len(root) != ed25519.PublicKeySize || draftDigest(inventory) != pilotInventory {
		return errInstallation
	}
	boot, err := fs.boot()
	if err != nil || boot == "" {
		return errInstallation
	}
	images, err := fs.images()
	if err != nil {
		return err
	}
	pins, err := fs.stores()
	if err != nil {
		return err
	}
	p := n1PermitRecord{Stores: pins, Images: images, EntryDigest: n1EntryDigest, PatchDigest: n1PatchDigest, ID: rand.Text(), Boot: boot, Project: pilotProject, Snapshot: pilotSnapshot, Entry: pilotEntry,
		Generation: 1, Device: metadata.Dev, Inode: metadata.Ino, Inventory: pilotInventory, Root: root}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	check := func() bool {
		st, e := fs.ready()
		return e == nil && st.Dev == metadata.Dev && st.Ino == metadata.Ino
	}
	// The permanent marker is written first. Interruption cannot restore virgin state.
	if err = publishN1File(filepath.Join(fs.install, "registration"), []byte(draftDigest(data)), 0444, check); err != nil {
		return err
	}
	return publishN1File(filepath.Join(fs.authority, "permit"), data, 0444, check)
}

func (fs n1AuthorityFiles) registered() (n1PermitRecord, string, error) {
	var empty n1PermitRecord
	st, err := fs.ready()
	if err != nil {
		return empty, "", err
	}
	data, err := fs.readPublic("permit")
	if err != nil || !fs.verifyMarker(data) {
		return empty, "", errInstallation
	}
	p, err := canonicalDraftRuleJSON[n1PermitRecord](data)
	if err != nil || len(p.Root) != ed25519.PublicKeySize || p.ID == "" || p.Generation != 1 ||
		p.Device != st.Dev || p.Inode != st.Ino || p.Project != pilotProject || p.Snapshot != pilotSnapshot ||
		p.Entry != pilotEntry || p.Inventory != pilotInventory {
		return empty, "", errInstallation
	}
	boot, err := fs.boot()
	if err != nil || boot == "" || p.Boot != boot {
		return empty, "", errInstallation
	}
	return p, draftDigest(data), nil
}

func (fs n1AuthorityFiles) permit() (n1PermitRecord, string, error) {
	p, digest, err := fs.registered()
	if err != nil {
		return n1PermitRecord{}, "", err
	}
	images, err := fs.images()
	if err != nil || p.Images != images || p.EntryDigest != n1EntryDigest || p.PatchDigest != n1PatchDigest {
		return n1PermitRecord{}, "", errInstallation
	}
	return p, digest, nil
}
