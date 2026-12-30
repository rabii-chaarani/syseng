package repositoryAdapter

import (
	"bytes"
	"context"
	"strconv"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Read an entire scope in two Git calls. Only object IDs from the verified
// commit's regular entries enter the batch protocol.
func (r *ImmutableGitReader) examinationBlobs(ctx context.Context, scope bc.EvidenceScope, dir string, files []ExaminationFile) (map[string][]byte, error) {
	snapshot, ok := r.scopes[scope]
	if !ok {
		return nil, errExaminationIndex
	}
	tree, err := r.gitOutput(ctx, snapshot, "ls-tree", "-rz", "--full-tree", snapshot.treeID, "--", dir)
	if err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, row := range bytes.Split(tree, []byte{0}) {
		if len(row) == 0 {
			continue
		}
		e, err := parseGitTreeEntry(row)
		if err != nil || e.typeName != "blob" || (e.mode != "100644" && e.mode != "100755") || !validGitObjectID(e.objectID, snapshot.objectFormat) || ids[string(e.name)] != "" {
			return nil, errExaminationIndex
		}
		ids[string(e.name)] = e.objectID
	}
	return r.readIndexBlobs(ctx, snapshot, dir, files, ids)
}

func (r *ImmutableGitReader) readIndexBlobs(ctx context.Context, s gitSnapshot, dir string, files []ExaminationFile, ids map[string]string) (map[string][]byte, error) {
	var batch strings.Builder
	var paths []string
	for _, file := range files {
		if !strings.HasPrefix(file.Path, dir+"/") {
			continue
		}
		id, ok := ids[file.Path]
		if !ok {
			return nil, errExaminationIndex
		}
		batch.WriteString(id + "\n")
		paths = append(paths, file.Path)
	}
	if len(paths) == 0 {
		return nil, errExaminationIndex
	}
	out, err := r.gitQuery(ctx, s, strings.NewReader(batch.String()), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	result := make(map[string][]byte, len(paths))
	for _, name := range paths {
		header, rest, found := bytes.Cut(out, []byte{'\n'})
		size, ok := strings.CutPrefix(string(header), ids[name]+" blob ")
		n, err := strconv.Atoi(size)
		if !found || !ok || err != nil || n < 0 || n >= len(rest) || rest[n] != '\n' {
			return nil, errExaminationIndex
		}
		result[name] = rest[:n]
		out = rest[n+1:]
	}
	if len(out) != 0 {
		return nil, errExaminationIndex
	}
	return result, nil
}
