package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	public     = "src/Syseng/contracts/types.gen.go"
	broker     = "src/Syseng/broker/contracts/types.gen.go"
	impact     = "src/Syseng/broker/codeEvidence/contracts/types.gen.go"
	design     = "src/Syseng/broker/designControl/contracts/types.gen.go"
	publicBase = "a258b06b5c5d0f667f87b697b5f18f7d6942db9a5a2f4f49c9fcf820d6f94087"
	mark       = "// UC12 R3 projection SHA-256: "
	baseScope  = "\tCompletedBaseScope *EvidenceScope `json:\"completedBaseScope,omitempty\"`\n"
)

var pins = map[string]string{
	public: "c9fa6b03844343c6e156cd092a32ff96e70a15ebd9cac131b149fcb9292704de",
	broker: "49b05be0b3ed0a8f116b8f0861f3e2246edbd9321005d0e227557c1cde683b91",
}

func validatePin(path, source string) error {
	if digest(source) != pins[path] {
		return fmt.Errorf("Missing or changed evidence: %s", path)
	}
	return nil
}
func format(gofmt, source string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, gofmt)
	cmd.Stdin = strings.NewReader(source)
	out, err := cmd.Output()
	return string(out), err
}

func section(source, first, after string) (string, error) {
	start := strings.Index(source, "// "+first+" represents ")
	if start < 0 {
		return "", fmt.Errorf("missing declaration %s", first)
	}
	end := strings.Index(source[start:], "// "+after+" represents ")
	if end < 0 {
		return "", fmt.Errorf("missing declaration %s", after)
	}
	return strings.TrimRight(source[start:start+end], " \t\r\n") + "\n", nil
}
func replaceStruct(original, standalone, name string) (string, error) {
	marker := "type " + name + " struct {"
	before, old, ok := strings.Cut(original, marker)
	_, fresh, found := strings.Cut(standalone, marker)
	_, after, end := strings.Cut(old, "\n}")
	body, _, closed := strings.Cut(fresh, "\n}")
	if !ok || !found || !end || !closed {
		return "", fmt.Errorf("missing struct %s", name)
	}
	return before + marker + body + "\n}" + after, nil
}
func project(path, original, standalone, revision string) (string, error) {
	if !strings.Contains(standalone, "// Model SHA-256: "+revision+"\n") {
		return "", errors.New("Different UC12 standalone model")
	}
	var extra string
	var err error
	switch path {
	case public:
		extra, err = section(standalone, "AssessChangeImpactWithEvidenceCall", "EditIntent")
		if err != nil {
			return "", err
		}
		extra = strings.ReplaceAll(extra, "[ImpactPath]", "[contractsSysengBrokerCodeEvidence.ImpactPath]")
	case broker:
		extra, err = section(standalone, "CompareCompletedImpactChange", "EditEvidence")
		if err != nil {
			return "", err
		}
		for _, name := range []string{"RepositoryEvidenceCall", "RepositoryEvidenceResult"} {
			original, err = replaceStruct(original, standalone, name)
			if err != nil {
				return "", err
			}
		}
		const dispatch = "type WorkflowDispatch struct {\n"
		original = strings.Replace(original, dispatch, dispatch+baseScope, 1)
	default:
		return "", errors.New("Unexpected UC12 projection target")
	}
	return original + "\n" + mark + revision + "\n" + extra, nil
}
func checkTransport(gofmt, path, live, standalone, revision, baseline string) error {
	original, _, ok := strings.Cut(live, "\n"+mark)
	if !ok {
		return errors.New("Missing UC12 projection marker")
	}
	if path == broker {
		var legacy strings.Builder
		for line := range strings.Lines(original) {
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(trimmed, "Uc12 ") && !strings.HasPrefix(trimmed, "CompletedBaseScope ") {
				legacy.WriteString(line)
			}
		}
		var err error
		original, err = format(gofmt, legacy.String())
		if err != nil {
			return err
		}
	}
	if digest(original) != baseline {
		return fmt.Errorf("UC12 projection changed earlier declarations: %s", path)
	}
	text, err := project(path, original, standalone, revision)
	if err != nil {
		return err
	}
	expected, err := format(gofmt, text)
	if err != nil {
		return err
	}
	if expected != live {
		return fmt.Errorf("UC12 projection differs from current contracts: %s", path)
	}
	return nil
}

// checkCurrent checks the same rendered catalog used for the live binding audit.
func checkCurrent(data currentProjection) error {
	for _, path := range []string{public, broker} {
		if err := validatePin(path, data.Live[path]); err != nil {
			return err
		}
		formatted, err := format(data.Gofmt, data.Rendered[path])
		if err != nil {
			return err
		}
		data.Rendered[path] = formatted
		base := publicBase
		if path == broker {
			base = data.BrokerBase
		}
		if err := checkTransport(data.Gofmt, path, data.Live[path], formatted, data.Revision, base); err != nil {
			return err
		}
	}
	if expected := declaration(data.Rendered[public], "ImpactPath"); expected == "" || expected != declaration(data.Live[impact], "ImpactPath") {
		return errors.New("The UC12 path type differs from its Code Evidence owner")
	}
	return checkFinal(data.Rendered[public], data.Live[public], data.Live[design], data.Base, data.Revision)
}

type currentProjection struct {
	Live, Rendered                    map[string]string
	Gofmt, Revision, Base, BrokerBase string
}
