// Command enrollmentcheck verifies the offline summary of a witnessed native run.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const gone = "Both temporary labels, paths and processes absent"

var absent = errors.New("Expected 3 reciprocal consumed enrollments, observed 0 with four stable roles and empty issuer state.")
var decimal = regexp.MustCompile(`^[0-9]+$`)
var digest = regexp.MustCompile(`^[0-9a-f]{64}$`)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: enrollmentcheck RUN")
		os.Exit(2)
	}
	if err := verify(os.Args[1]); err != nil {
		if err == absent {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "Invalid qualification run:", err)
		os.Exit(2)
	}
	fmt.Println("Verified three independently observed reciprocal enrollments and retirement controls")
}

func verify(dir string) error {
	for _, step := range []string{"launch", "postflight"} {
		b, err := os.ReadFile(filepath.Join(dir, step+".exit"))
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(b)) != "0" {
			return errors.New(step)
		}
	}
	lines := func(file string) ([]string, error) {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if !utf8.Valid(data) {
			return nil, fmt.Errorf("invalid UTF-8 in %s", file)
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		return strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n"), err
	}
	log, err := lines("launch.log")
	if err != nil {
		return err
	}
	post, err := lines("postflight.log")
	if err != nil {
		return err
	}
	if !slices.Contains(post, gone) || !slices.Contains(post, "No service processes remain") {
		return errors.New("residual resources")
	}
	if !slices.Contains(log, "Operation status 0 teardown status 0") || !slices.Contains(log, "System jobs absent and private stores empty") {
		return errors.New("teardown")
	}
	return observe(log)
}

func cohort(log []string, key string) ([]string, error) {
	var ids []string
	for _, row := range log {
		if !strings.HasPrefix(row, key+" cohort ") {
			continue
		}
		if ids != nil {
			return nil, errors.New(key)
		}
		ids = strings.Fields(row)[2:]
	}
	if len(ids) != 4 {
		return nil, errors.New(key)
	}
	for i, id := range ids {
		n := strings.TrimLeft(id, "0")
		if !decimal.MatchString(id) || n == "" || n == "1" || slices.Contains(ids[:i], id) {
			return nil, errors.New(key)
		}
	}
	return ids, nil
}

func observe(log []string) error {
	ids, err := cohort(log, "Live")
	if err != nil {
		return err
	}
	stable, err := cohort(log, "Stable")
	if err != nil {
		return err
	}
	if !slices.Equal(ids, stable) {
		return errors.New("changed role")
	}
	suffix := " cohort " + strings.Join(ids, " ")
	start, end := slices.Index(log, "Live"+suffix), slices.Index(log, "Stable"+suffix)
	if start < 0 {
		return fmt.Errorf("'Live%s' is not in list", suffix)
	}
	if end < 0 {
		return fmt.Errorf("'Stable%s' is not in list", suffix)
	}
	teardown := slices.Index(log[start:], gone)
	if start < end && teardown < 0 {
		return fmt.Errorf("'%s' is not in list", gone)
	}
	if end <= start || teardown <= end-start {
		return errors.New("observation order")
	}
	rows := log[start+1 : end]
	missing := []string{"Absent broker.sock", "Absent host.sock", "Absent dispatch.sock", "Issuer state empty"}
	if allOnce(rows, missing) {
		for _, row := range log {
			if strings.Contains(row, "Enrolled ") {
				return errors.New("conflicting result")
			}
		}
		return absent
	}
	for _, item := range missing {
		if slices.Contains(log, item) {
			return errors.New("partial evidence")
		}
	}
	keys := map[string]bool{}
	for i, role := range []string{"broker", "host", "dispatch"} {
		prefix := "Enrolled " + role + " "
		var hits []string
		for _, line := range rows {
			if strings.HasPrefix(line, prefix) {
				hits = append(hits, line)
			}
		}
		if len(hits) != 1 {
			return errors.New(role)
		}
		key, ok := strings.CutPrefix(hits[0], prefix+ids[i+1]+" reciprocal consumed closed ")
		if !ok || !digest.MatchString(key) {
			return errors.New(role + " receipt")
		}
		keys[key] = true
	}
	if len(keys) != 3 {
		return errors.New("key reuse")
	}
	for _, control := range []string{"substitute", "replay", "expiry", "retirement", "fresh restart", "no inheritance"} {
		if !allOnce(rows, []string{"Verified " + control}) {
			return errors.New(control)
		}
	}
	return nil
}

func allOnce(rows, required []string) bool {
	for _, item := range required {
		i := slices.Index(rows, item)
		if i < 0 || slices.Contains(rows[i+1:], item) {
			return false
		}
	}
	return true
}
