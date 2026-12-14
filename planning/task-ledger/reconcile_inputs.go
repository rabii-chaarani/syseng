package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type snapshot struct {
	Approved      map[string]string
	Root          string
	Model         string
	ManifestModel string
	Files         map[string]string
	Manifest      []byte `json:"-"`
}

func fingerprint(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func capture(root string) (snapshot, error) {
	if root == "" {
		return snapshot{}, fmt.Errorf("supply --root for initial audit")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return snapshot{}, err
	}
	s := snapshot{Root: root, Files: map[string]string{}}
	digest := sha256.New()
	for _, dir := range []string{"model", "src", "tests", "planning/internal", "planning/tdd-plan", "planning/task-ledger"} {
		err = filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), ".") || d.Name() == "__pycache__" {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Name() == ".DS_Store" || strings.Contains(d.Name(), ".sqlite") || strings.HasSuffix(path, ".pyc") {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("unverified symlink: %s", path)
			}
			name, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			name = filepath.ToSlash(name)
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			s.Files[name] = fingerprint(data)
			return nil
		})
		if err != nil {
			return s, err
		}
	}
	for _, name := range sortedIDs(s.Files) {
		if strings.HasPrefix(name, "model/") && strings.HasSuffix(name, ".sysml") {
			sum, err := hex.DecodeString(s.Files[name])
			if err != nil {
				return s, err
			}
			digest.Write([]byte(name + "\x00"))
			digest.Write(sum)
		}
	}
	s.Model = fmt.Sprintf("%x", digest.Sum(nil))
	for _, name := range []string{"go.mod", "go.sum", ".opensysml-go.json"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return s, err
		}
		s.Files[name] = fingerprint(data)
		if name == ".opensysml-go.json" {
			s.Manifest = data
			var m struct{ Model string }
			if err = json.Unmarshal(data, &m); err != nil {
				return s, err
			}
			s.ManifestModel = m.Model
		}
	}
	return s, nil
}

func hashValue(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return fingerprint(b)
}

// Read all persisted plan inputs at one transaction revision, including claims.
func ledgerRevision(tx *sql.Tx, s snapshot) (string, error) {
	h := sha256.New()
	enc := json.NewEncoder(h)
	if err := enc.Encode(s); err != nil {
		return "", err
	}
	for _, table := range []string{"tasks", "prerequisites", "metadata", "task_subtasks", "plan_nodes", "plan_edges", "plan_history", "plan_receipts", "plan_config"} {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n); err != nil {
			return "", err
		}
		if n == 0 {
			continue
		}
		rows, err := tx.Query("SELECT * FROM " + table + " ORDER BY 1,2")
		if err != nil {
			return "", err
		}
		cols, err := rows.Columns()
		if err != nil {
			rows.Close()
			return "", err
		}
		vals := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range vals {
			ptr[i] = &vals[i]
		}
		for rows.Next() {
			if err = rows.Scan(ptr...); err != nil {
				break
			}
			if err = enc.Encode(vals); err != nil {
				break
			}
		}
		rows.Close()
		if err != nil {
			return "", err
		}
		if err = rows.Err(); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
