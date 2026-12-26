//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"net"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

const N1JobLabel = "local.syseng.codebasegraph.needs"

func n1RunningJob(ctx context.Context, pid int) bool {
	cmd := exec.CommandContext(ctx, "/bin/launchctl", "print", "system/"+N1JobLabel)
	cmd.Dir = "/private/var/empty"
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	out, e := cmd.Output()
	return e == nil && n1JobMatches(string(out), pid)
}

func n1JobMatches(report string, pid int) bool {
	root := installedN1Files().install
	first, body, ok := strings.Cut(report, "\n")
	if !ok || first != "system/"+N1JobLabel+" = {" || pid < 2 {
		return false
	}
	want := map[string]string{"path": root + "/job.plist", "program": root + "/bootstrap", "pid": strconv.Itoa(pid), "state": "running", "endpoints": "{"}
	seen := map[string]bool{}
	inside := false
	service := ""
	for line := range strings.SplitSeq(body, "\n") {
		if inside {
			switch line {
			case "\t}":
				inside = false
			case "\t\t}":
				service = ""
			case "\t\t\tmanaged = 1":
				if service == "" || seen[service] {
					return false
				}
				seen[service] = true
			default:
				if strings.HasPrefix(line, "\t\t\"") {
					service = strings.TrimSuffix(strings.TrimPrefix(line, "\t\t\""), "\" = {")
					if service != N1JobLabel+".host" && service != N1JobLabel+".adapter" {
						return false
					}
				}
			}
			continue
		}
		key, val, found := strings.Cut(strings.TrimPrefix(line, "\t"), " = ")
		if expected, relevant := want[key]; found && relevant {
			if val != expected || seen[key] {
				return false
			}
			seen[key] = true
			inside = key == "endpoints"
		}
	}
	return !inside && len(seen) == len(want)+2
}

// LOCAL_PEERCRED is the connection-time shim identity. liveLaunch checks
// the post-exec PID, lifetime, image and service account independently.
func n1RootPID(conn *net.UnixConn) int {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0
	}
	var pid int
	err = raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		if e != nil || cred == nil || cred.Uid != 0 {
			return
		}
		if p, e := unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID); e == nil && p > 1 {
			pid = p
		}
	})
	if err != nil {
		return 0
	}
	return pid
}

func (fs n1AuthorityFiles) installerPeer(conn *net.UnixConn) (func() bool, error) {
	pid := n1RootPID(conn)
	p, _, err := fs.permit()
	if pid == 0 || err != nil {
		return nil, errInstallation
	}
	installer, err := fs.role(pid, 0, "installer", p.Images[0].Hash)
	if err != nil {
		return nil, err
	}
	return func() bool {
		current, e := fs.role(pid, 0, "installer", p.Images[0].Hash)
		return e == nil && current == installer && n1RootPID(conn) == pid
	}, nil
}

// The connection credential stays root. After a descriptor transfer Darwin
// reports the PID of the last sender, even on the same connection.
func N1JobWriter(ctx context.Context, c *net.UnixConn, job, writer int) bool {
	return c != nil && job > 1 && writer > 1 && n1RootPID(c) == writer && n1RunningJob(ctx, job)
}

func N1JobPeer(ctx context.Context, c *net.UnixConn, pid int) bool {
	return N1JobWriter(ctx, c, pid, pid)
}
