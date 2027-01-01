// Command projection checks generated contracts against independent product projections.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

type manifest struct {
	Model string
	Files map[string]string
}

func readManifest(root string) (manifest, error) {
	var m manifest
	b, err := os.ReadFile(filepath.Join(root, ".opensysml-go.json"))
	if err != nil {
		return m, err
	}
	var fields map[string]json.RawMessage
	if !utf8.Valid(b) || json.Unmarshal(b, &fields) != nil || json.Unmarshal(fields["model"], &m.Model) != nil || m.Model == "" {
		return m, errors.New("invalid manifest model")
	}
	if raw, ok := fields["files"]; ok {
		err = json.Unmarshal(raw, &m.Files)
	}
	return m, err
}
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func modelRevision() (string, error) {
	h := sha256.New()
	var paths []string
	err := filepath.WalkDir("model", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(path) == ".sysml" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", errors.New("No SysML source files found.")
	}
	slices.Sort(paths)
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		hash := sha256.Sum256(b)
		h.Write([]byte(filepath.ToSlash(path) + "\x00"))
		h.Write(hash[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func declaration(src, name string) string {
	start := strings.Index(src, "// "+name+" represents ")
	if start < 0 {
		return ""
	}
	block, _, _ := strings.Cut(src[start:], "\n// ")
	return strings.Join(strings.Fields(block), " ")
}
func checkFinal(standalone, product, owner, base, revision string) error {
	if !strings.Contains(standalone, "// Model SHA-256: "+revision+"\n") {
		return errors.New("Regenerate standalone contracts for the current model")
	}
	if !strings.Contains(product, "// Base model SHA-256: "+base+"\n") || !strings.Contains(product, "// UC01 final review projection SHA-256: "+revpin.Projection(revision)+"\n") {
		return errors.New("Missing separate base and final review model provenance")
	}
	if expected := declaration(standalone, "StandaloneDesignStatus"); expected == "" || expected != declaration(product, "StandaloneDesignStatus") {
		return errors.New("The standalone Design status differs from its model")
	}
	const control = "contractsSysengBrokerDesignControl."
	designReply := strings.NewReplacer("contractbase.", "", control, "").Replace(declaration(product, "DesignReply"))
	if designReply == "" || declaration(standalone, "DesignReply") != designReply {
		return errors.New("The integrated Design reply differs from its model")
	}
	for _, name := range []string{"UC01Decision", "UC01FinalOffer", "UC01FeedbackKind"} {
		if expected := declaration(standalone, name); expected == "" || expected != declaration(owner, name) {
			return fmt.Errorf("The Design Control declaration differs for %s", name)
		}
	}
	symbols := regexp.MustCompile(`\b(UC01Decision|UC01FinalOffer|UC01FeedbackKind|UC01Outcome)\b`)
	for _, name := range []string{"DecideReviewOffer", "ReviewReceipt", "UC01FinalConfirmation"} {
		src := declaration(standalone, name)
		if revision == revpin.WorkspaceInterfaces && name == "ReviewReceipt" {
			// The installed review channel predates the optional workspace settings reply.
			const field = "Settings *ApprovalSettings `json:\"settings,omitempty\"` "
			if strings.Count(src, field) != 1 {
				return errors.New("unexpected workspace settings declaration")
			}
			src = strings.Replace(src, field, "", 1)
		}
		var expected strings.Builder
		pos := 0
		for _, match := range symbols.FindAllStringIndex(src, -1) {
			start, end := match[0], match[1]
			if start > 0 && src[start-1] == '.' {
				continue
			}
			expected.WriteString(src[pos:start])
			if src[start:end] == "UC01Outcome" {
				expected.WriteString("contractbase.")
			} else {
				expected.WriteString(control)
			}
			pos = start
		}
		expected.WriteString(src[pos:])
		if src == "" || expected.String() != declaration(product, name) {
			return fmt.Errorf("Standalone and integrated contracts differ for %s", name)
		}
	}
	return nil
}
func readText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(b) {
		return "", fmt.Errorf("invalid UTF-8 in %s", path)
	}
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(b)), nil
}

func checkGenerated(dir string) error {
	m, err := readManifest(".")
	if err != nil {
		return err
	}
	standalone, err := readText(filepath.Join(dir, public))
	if err != nil {
		return err
	}
	product, err := readText(public)
	if err != nil {
		return err
	}
	owner, err := readText(design)
	if err != nil {
		return err
	}
	revision, err := modelRevision()
	if err != nil {
		return err
	}
	return checkFinal(standalone, product, owner, m.Model, revision)
}

func main() {
	if len(os.Args) != 2 && !(len(os.Args) == 3 && os.Args[1] == "--current") {
		fmt.Fprintln(os.Stderr, "usage: projection GENERATED")
		os.Exit(2)
	}
	if len(os.Args) == 3 {
		var data currentProjection
		if err := json.NewDecoder(os.Stdin).Decode(&data); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		data.Gofmt = os.Args[2]
		if err := checkCurrent(data); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := checkGenerated(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Verified three final review declarations and three Design Control types")
}
