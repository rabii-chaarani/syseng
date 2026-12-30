package nativeSetup_test

import (
	"context"
	"crypto/rand"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func contents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return string(data)
}

type layoutEntry struct {
	inode uint64
	mode  fs.FileMode
	data  string
}

func inventory(t *testing.T, root string) map[string]layoutEntry {
	t.Helper()
	entries := map[string]layoutEntry{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == root {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		entry := layoutEntry{inode: info.Sys().(*syscall.Stat_t).Ino, mode: info.Mode()}
		if info.Mode()&os.ModeSymlink != 0 {
			entry.data, err = os.Readlink(path)
		} else if info.Mode().IsRegular() {
			entry.data = contents(t, path)
		}
		entries[path] = entry
		return err
	})
	must(t, err)
	return entries
}

func replaceOnce(t *testing.T, text, old, new string) string {
	t.Helper()
	if strings.Count(text, old) != 1 {
		t.Fatalf("expected one %q", old)
	}
	return strings.Replace(text, old, new, 1)
}

func TestNativeLayout(t *testing.T) {
	if os.Getuid() == 0 {
		t.Fatal("use a non-root test process")
	}
	for _, mode := range []string{"store", "inventory"} {
		t.Run(mode, func(t *testing.T) {
			dir, err := os.MkdirTemp("/private/tmp", "layout-")
			must(t, err)
			t.Cleanup(func() { must(t, os.RemoveAll(dir)) })
			root := dir
			if mode == "store" {
				root = filepath.Join(dir, "store")
				must(t, os.Mkdir(root, 0700))
			}
			for _, name := range []string{"backup", "controller", "journal", "records"} {
				must(t, os.Mkdir(filepath.Join(root, name), 0700))
			}
			must(t, os.WriteFile(root+"/bootstrap-ready", []byte("native407\n"), 0600))
			must(t, os.WriteFile(root+"/controller/lease", nil, 0600))
			var keep [32]byte
			if mode == "store" {
				rand.Read(keep[:])
				must(t, os.WriteFile(root+"/records/keep", keep[:], 0600))
			}
			script := replaceOnce(t, contents(t, "../../../src/Syseng/nativeSetup/layout.sh"), "root=/private/var/db/syseng-native-test-407", "root="+root)
			script = replaceOnce(t, script, "owner=0", "owner="+strconv.Itoa(os.Getuid()))
			run := func(action string, ok bool, change ...string) {
				t.Helper()
				before := inventory(t, root)
				source := script
				if len(change) > 0 {
					source = replaceOnce(t, script, change[0], change[1])
				}
				timeout := 12 * time.Second
				if mode == "inventory" {
					timeout = 15 * time.Second
				}
				ctx, cancel := context.WithTimeout(t.Context(), timeout)
				defer cancel()
				cmd := exec.CommandContext(ctx, "/bin/sh", "-c", source, "native-layout", action)
				if mode == "store" {
					cmd.Dir = "/"
					cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
				}
				out, err := cmd.CombinedOutput()
				if ctx.Err() != nil || cmd.ProcessState == nil || (err == nil) != ok {
					t.Fatalf("%s got %v, want success %v: %s", action, err, ok, out)
				}
				if !ok && !maps.Equal(inventory(t, root), before) {
					t.Fatalf("%s denial changed the installation", action)
				}
				if mode == "store" && contents(t, root+"/records/keep") != string(keep[:]) {
					t.Fatal("records changed")
				}
			}
			if mode == "store" {
				checkLayout(t, root, run)
			} else {
				checkReplacements(t, root, run)
			}
		})
	}
}

type layoutCommand func(string, bool, ...string)

func checkLayout(t *testing.T, root string, run layoutCommand) {
	site := root + "/deployment"
	absent := func() {
		if _, err := os.Lstat(site); !os.IsNotExist(err) {
			t.Fatal("unexpected deployment")
		}
	}
	run("check", false)
	run("../../bad", false)
	run("prepare", false, "minimum_kib=1048576", "minimum_kib=999999999999")
	absent()
	lease, err := os.Open(root + "/controller/lease")
	must(t, err)
	defer lease.Close()
	must(t, syscall.Flock(int(lease.Fd()), syscall.LOCK_EX|syscall.LOCK_NB))
	run("prepare", false)
	must(t, syscall.Flock(int(lease.Fd()), syscall.LOCK_UN))
	absent()
	must(t, os.Symlink(root+"/backup", site))
	run("prepare", false)
	if len(inventory(t, root+"/backup")) != 0 {
		t.Fatal("backup changed")
	}
	must(t, os.Remove(site))
	must(t, os.Mkdir(site, 0700))
	run("prepare", false)
	run("check", false)
	must(t, os.Remove(site))
	must(t, os.Chmod(root, 0750))
	run("prepare", false)
	must(t, os.Chmod(root, 0700))
	run("prepare", true)
	run("prepare", false)
	run("check", true)
	run("check", true)
	meta := site + "/release"
	data := contents(t, meta)
	must(t, os.WriteFile(meta, []byte("invalid"), 0600))
	run("check", false)
	must(t, os.WriteFile(meta, []byte(data), 0600))
	must(t, os.Link(meta, root+"/second"))
	run("check", false)
	must(t, os.Remove(root+"/second"))
	for _, file := range []string{site, site + "/bin", site + "/run", meta} {
		info, err := os.Stat(file)
		must(t, err)
		must(t, os.Chmod(file, info.Mode().Perm()|0040))
		run("check", false)
		must(t, os.Chmod(file, info.Mode().Perm()))
	}
	must(t, os.Rename(site+"/bin", root+"/saved-bin"))
	must(t, os.Symlink(root+"/backup", site+"/bin"))
	run("check", false)
	must(t, os.Remove(site+"/bin"))
	must(t, os.Rename(root+"/saved-bin", site+"/bin"))
	must(t, os.WriteFile(site+"/run/live", nil, 0600))
	run("retire", false)
	if contents(t, meta) != data {
		t.Fatal("release changed")
	}
	must(t, os.Remove(site+"/run/live"))
	run("retire", true)
	absent()
	info, err := os.Stat(root + "/bootstrap-ready")
	must(t, err)
	if !info.Mode().IsRegular() {
		t.Fatal("bootstrap marker lost")
	}
	run("retire", false)
}

func checkReplacements(t *testing.T, root string, run layoutCommand) {
	run("prepare", true)
	site := root + "/deployment"
	must(t, os.WriteFile(site+"/unknown", []byte("preserve me"), 0600))
	run("check", false)
	run("retire", false)
	must(t, os.Remove(site+"/unknown"))
	for _, name := range []string{"run", "bin"} {
		path := site + "/" + name
		must(t, os.Rename(path, root+"/original"))
		must(t, os.Mkdir(path, 0700))
		run("check", false)
		run("retire", false)
		must(t, os.Remove(path))
		must(t, os.Rename(root+"/original", path))
		run("check", true)
	}
	for _, action := range []string{"check", "retire"} {
		run(action, false, "/usr/bin/find deployment", "/usr/bin/false deployment")
	}
	run("retire", true)
}
