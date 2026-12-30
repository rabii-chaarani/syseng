// Command requirepasses checks the named test events required by milestone-one.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func check(name string, input io.Reader) error {
	gate, ok := gates[name]
	if !ok {
		return fmt.Errorf("unknown gate %q", name)
	}
	passed := map[string]bool{}
	lines := bufio.NewReader(input)
	for n := 1; ; n++ {
		line, err := lines.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if len(line) == 0 {
			break
		}
		var event map[string]any
		if err := json.Unmarshal(line, &event); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
		if _, ok := event["Action"]; !ok {
			return fmt.Errorf("line %d: missing Action", n)
		}
		if event["Action"] != "pass" {
			continue
		}
		key, valid := event["Test"].(string)
		if !valid && event["Test"] != nil {
			return fmt.Errorf("line %d: invalid Test", n)
		}
		if name == "results" {
			pkg, ok := event["Package"].(string)
			if !ok {
				return fmt.Errorf("line %d: missing Package", n)
			}
			key = pkg + " " + key
		}
		passed[key] = true
	}
	var missing []string
	for _, key := range gate.required {
		if passed[key] {
			continue
		}
		if pkg, test, ok := strings.Cut(key, " "); ok {
			missing = append(missing, fmt.Sprintf("('%s', '%s')", pkg, test))
		} else {
			missing = append(missing, "'"+key+"'")
		}
	}
	if len(missing) != 0 {
		return fmt.Errorf("%s[%s]", gate.message, strings.Join(missing, ", "))
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: requirepasses GATE < results.jsonl")
		os.Exit(2)
	}
	if err := check(os.Args[1], os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
