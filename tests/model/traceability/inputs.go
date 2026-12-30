package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	manifestFile    = ".opensysml-go.json"
	history         = "c7bb70e7712af755244af3d30b0e27f493878a6a824268c44610cdd4994a7a10"
	reviewedRuntime = "d8ff56d671c410f4a93d96946d53bc4dd91a668989d19c91b66cba55d9f675d5"
	public          = "src/Syseng/contracts/types.gen.go"
	broker          = "src/Syseng/broker/contracts/types.gen.go"
)

var pins = map[string]string{
	public: "c9fa6b03844343c6e156cd092a32ff96e70a15ebd9cac131b149fcb9292704de",
	broker: "49b05be0b3ed0a8f116b8f0861f3e2246edbd9321005d0e227557c1cde683b91",
}

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func comparePaths(a, b string) int {
	return strings.Compare(strings.ReplaceAll(a, "/", "\x00"), strings.ReplaceAll(b, "/", "\x00"))
}
func files(root, dir string, selectFile func(string) bool) ([]string, error) {
	var names []string
	err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
		if os.IsNotExist(err) && p == filepath.Join(root, dir) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.IsDir() || !selectFile(d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		names = append(names, filepath.ToSlash(rel))
		return nil
	})
	return names, err
}
func modelFiles(root string) ([]string, error) {
	return files(root, "model", func(n string) bool { return strings.HasSuffix(n, ".sysml") })
}
func snapshot(root, dest string, names []string) (string, []string, error) {
	h := sha256.New()
	var paths []string
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return "", nil, err
		}
		target := filepath.Join(dest, name)
		if dest != "" {
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				return "", nil, err
			}
			if err := os.WriteFile(target, b, 0600); err != nil {
				return "", nil, err
			}
			paths = append(paths, target)
		}
		h.Write([]byte(name + "\x00"))
		d := sha256.Sum256(b)
		h.Write(d[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil)), paths, nil
}
func requireSnapshot(root, revision string, names []string) error {
	actual, _, err := snapshot(root, "", names)
	if err != nil {
		return err
	}
	if actual != revision {
		return errors.New("Model snapshot changed during verification")
	}
	return nil
}
func inputDigest(root string) (string, error) {
	names := []string{"go.mod", "go.sum", manifestFile, "planning/go_binding_parser.go.txt"}
	for _, spec := range [][2]string{{"model", "*.sysml"}, {"src", "*.go"}, {"src", "*.m"}, {"tests", "*.go"}, {"tests/model", "*.py"}, {"tests/Syseng/broker/managed", "*.go.txt"}, {"planning", "go_compiler*.py"}, {"tests/model/internal/owner", "cases.json"}} {
		found, err := files(root, spec[0], func(name string) bool { ok, _ := path.Match(spec[1], name); return ok })
		if err != nil {
			return "", err
		}
		names = append(names, found...)
	}
	slices.SortFunc(names, comparePaths)
	h := sha256.New()
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return "", err
		}
		h.Write([]byte(name + "\x00" + hash(b)))
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func checked(root, name, pin string) ([]byte, error) {
	if path.Clean(name) != name || strings.ContainsAny(name, "\\:") || !filepath.IsLocal(name) || name != manifestFile && (!strings.HasSuffix(name, ".go") || !(strings.HasPrefix(name, "src/") || strings.HasPrefix(name, "tests/"))) {
		return nil, fmt.Errorf("Invalid generated path %q", name)
	}
	target := root
	for _, part := range strings.Split(name, "/") {
		target = filepath.Join(target, part)
		info, err := os.Lstat(target)
		if err != nil {
			return nil, fmt.Errorf("Missing or changed evidence: %s: %w", name, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("Generated path crosses a link or reparse point: %s", target)
		}
	}
	b, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	if hash(b) != pin {
		return nil, fmt.Errorf("Missing or changed evidence: %s", name)
	}
	return b, nil
}

type publication struct {
	Model, Go, OpenSysML string
	Files                map[string]string
	ActionBindings       []node
	Locations            map[string]map[string]node `json:"-"`
	Sources              map[string]string          `json:"-"`
}

func installed(root string) (publication, error) {
	var p publication
	b, err := checked(root, manifestFile, history)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, err
	}
	for name, pin := range p.Files {
		if override := pins[name]; override != "" {
			pin = override
		}
		if _, err := checked(root, name, pin); err != nil {
			return p, err
		}
	}
	generated, err := files(root, "src", func(n string) bool { return strings.HasSuffix(n, ".gen.go") })
	if err != nil {
		return p, err
	}
	for _, n := range generated {
		if _, ok := p.Files[n]; !ok {
			return p, errors.New("Unreviewed generated Go files outside the installed inventory")
		}
	}
	p.Sources = map[string]string{}
	p.Locations = map[string]map[string]node{}
	for _, row := range p.ActionBindings {
		table := child(row, "table")
		file := field(table, "path")
		if _, ok := p.Sources[file]; ok {
			continue
		}
		owner := path.Dir(path.Dir(file))
		for _, k := range []string{file, owner + "/behavior_program.gen.go", owner + "/behavior_api.gen.go"} {
			if _, ok := p.Sources[k]; ok {
				continue
			}
			b, err := checked(root, k, p.Files[k])
			if err != nil {
				return p, err
			}
			if !utf8.Valid(b) {
				return p, fmt.Errorf("invalid UTF-8 in %s", k)
			}
			p.Sources[k] = string(b)
		}
		literal := regexp.MustCompile("(?ms)^const " + regexp.QuoteMeta(field(table, "symbol")) + " = `(.*?)`\n").FindStringSubmatch(p.Sources[file])
		if literal == nil {
			return p, fmt.Errorf("Missing table literal in %s", file)
		}
		var content node
		if err := json.Unmarshal([]byte(strings.ReplaceAll(literal[1], "` + \"`\" + `", "`")), &content); err != nil {
			return p, err
		}
		key := field(content, "name")
		if p.Locations[owner] == nil {
			p.Locations[owner] = map[string]node{}
		}
		if key == "" || p.Locations[owner][key] != nil {
			return p, fmt.Errorf("Ambiguous table for %s", key)
		}
		p.Locations[owner][key] = table
	}
	return p, nil
}

func observe(ctx context.Context, root string, request node, result any) error {
	b, err := json.Marshal(request)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "python3", "-B", "tests/model/traceability/compiler_observation.py")
	cmd.Dir = root
	cmd.Stdin = bytes.NewReader(b)
	var diag bytes.Buffer
	cmd.Stderr = &diag
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("%w: %s", err, diag.String())
	}
	return json.Unmarshal(out, result)
}
