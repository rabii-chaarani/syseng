//go:build ignore

// Offline receipt verifier for the pinned native installer run and its tests.
package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func require(ok bool, label string) {
	if !ok {
		panic("missing or ambiguous " + label)
	}
}
func read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.ReplaceAll(strings.ReplaceAll(string(b), "\r\n", "\n"), "\r", "\n")
}
func one(text, prefix string) string {
	result := ""
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, prefix) {
			require(result == "", prefix)
			result = line
		}
	}
	require(result != "", prefix)
	return result
}

var hex = regexp.MustCompile("^[a-f0-9]{64}$")

func distinct(set map[string]bool, s string) {
	require(hex.MatchString(s) && s != strings.Repeat("0", 64) && !set[s], "distinct digest")
	set[s] = true
}
func main() {
	require(len(os.Args) == 2, "run path")
	dir := os.Args[1] + "/"
	for _, k := range []string{"launch", "postflight", "wrapper", "tests"} {
		require(strings.TrimSpace(read(dir+k+".exit")) == "0", k)
	}
	post := read(dir + "postflight.log")
	require(post == read(dir+"terminal.log") && strings.Contains(post, "No Syseng processes remain") && strings.Contains(post, "Both temporary labels, paths and processes absent"), "independent postflight")
	tests := read(dir + "tests.log")
	for _, name := range []string{"TestRepeatAcknowledgment", "TestElapsedDeadline", "TestSpendOnceEvenIfAckLost", "TestUnixExchangeClosure", "TestReplayAfterRestart", "TestLostExecutionIdentity", "TestRouteBarrier", "TestGrantContextIsAuthenticated"} {
		require(strings.Contains(tests, "--- PASS: "+name+" ("), name)
	}
	require(!strings.Contains(tests, "FAIL"), "Go controls")
	raw := read(dir + "launch.log")
	runs := strings.Split("\n"+raw, "\nTrial ")
	require(len(runs) == 5, "cohort count")
	keys := map[string]bool{}
	receipts := map[string]bool{}
	acks := map[string]bool{}
	gens := map[string]bool{}
	rosters := map[string]bool{}
	var success []string
	roles := []string{"control", "broker", "host", "dispatch"}
	for i, label := range []string{"expired", "first", "loss", "primary"} {
		run := runs[i+1]
		require(strings.HasPrefix(run, label+"\n") && strings.TrimSpace(run[strings.LastIndex(run, "\nComplete ")+1:]) == "Complete "+label, label)
		require(strings.Contains(run, "System jobs absent and private stores empty"), "protected stores")
		ids := strings.Fields(one(run, "Witnessed "))[1:]
		require(len(ids) == 4, "four roles")
		for n, id := range ids {
			value, err := strconv.Atoi(id)
			require(err == nil && value > 1 && one(run, "verified "+roles[n]+" ") == "verified "+roles[n]+" "+id, "verified job")
			for _, prior := range ids[:n] {
				require(prior != id, "pid alias")
			}
			expected := "0"
			if label == "expired" {
				expected = "72"
			} else if label == "loss" {
				expected = "70"
				if n == 2 {
					expected = "71"
				}
			}
			require(one(run, "Exit "+roles[n]+" ") == "Exit "+roles[n]+" "+expected, "typed disposition")
		}
		if label == "expired" {
			require(!strings.Contains(run, "handoff-v1 ") && strings.Contains(run, "Expired scope rejected before grants"), "native expiry")
			continue
		}
		closing := one(run, "Closed cohort ")
		require(strings.Contains(run, "Verified socket revocation and no remaining role children or installer pairs for "+label), "revocation and inheritance")
		require(closing == "Closed cohort "+strings.Join(ids, " "), "stable lifetime window")
		start := strings.Index(run, "Witnessed ")
		end := strings.Index(run, closing)
		require(start < end && strings.Contains(run[end:], "Both temporary labels, paths and processes absent"), "closure and teardown")
		events := run[start:end]
		expect := 6
		if label == "loss" {
			expect = 8
			for _, msg := range []string{" dispatch controller-denied-host ", " host host-denied "} {
				require(strings.Count(events, msg) == 1, "cross-role rejection")
			}
			x := strings.Fields(one(run, "Retired host "))
			require(len(x) == 6 && x[2] == ids[2] && x[5] != x[2], "same-image replacement")
		}
		require(strings.Count(events, "handoff-v1 ") == expect && strings.Count(run, "handoff-v1 ") == expect, "event count")
		var controller, gen, roster string
		for n, role := range roles[1:] {
			var pair [2][]string
			for _, line := range strings.Split(events, "\n") {
				f := strings.Fields(line)
				if len(f) != 9 || f[0] != "handoff-v1" || f[2] != role {
					continue
				}
				if f[3] == "controller-consumed-closed" {
					pair[0] = f
				}
				if f[3] == "participant-ack-closed" {
					pair[1] = f
				}
			}
			a, b := pair[0], pair[1]
			require(len(a) == 9 && len(b) == 9 && a[1] == b[1] && strings.Join(a[4:], " ") == strings.Join(b[4:], " "), "signed pair "+role)
			if n == 0 {
				controller = a[4]
				gen = a[1]
				roster = a[8]
				distinct(keys, controller)
				distinct(gens, gen)
				distinct(rosters, roster)
			}
			require(a[4] == controller && a[1] == gen && a[8] == roster, "common issuer")
			distinct(keys, a[5])
			distinct(receipts, a[6])
			distinct(acks, a[7])
			if label == "primary" {
				success = append(success, fmt.Sprintf("Enrolled %s %s reciprocal consumed closed %s", role, ids[n+1], a[6]))
			}
		}
		if label == "primary" {
			require(len(keys) == 12 && len(acks) == 9 && len(receipts) == 9, "restart evidence")
			fmt.Println("Live cohort", strings.Join(ids, " "))
			for _, row := range success {
				fmt.Println(row)
			}
			for _, check := range []string{"substitute", "replay", "expiry", "retirement", "fresh restart", "no inheritance"} {
				fmt.Println("Verified", check)
			}
			fmt.Println("Stable cohort", strings.Join(ids, " "))
			fmt.Println("Both temporary labels, paths and processes absent")
			fmt.Println("Operation status 0 teardown status 0")
			fmt.Println("System jobs absent and private stores empty")
		}
	}
}
