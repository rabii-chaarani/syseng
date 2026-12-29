package runtimeinputs_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	publishedModel               = "7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd"
	uc05Model                    = "21bae2722863822691008f25957d8078772561ddc0e279c2d92f73b604f6d22b"
	uc05VerificationCleanupModel = "3c5b1201eda02663a8e043493b8aaae85741eea13f7a1ae9d862cc351ded6090"
	uc05EmitterCleanupModel      = "b895ce7345220854e2b0e52ac2f1242b9b11301e90318d24a1cea76533d1f4b5"
	uc05EmitterPreCleanupModel   = "71a6602fa548b56c6d4b32187cbd9d6c5e7897bd0d2feb9b721830f37a0f3121"
	uc01UC02UC08Model            = "42801e38e68d7fe3557d50b18e93b89669be9e844e6bd64b7b323a375a52866e"
	uc02UC08Model                = "710df4d46eba6378b59b5999aa6fd2316f4fc3c97ce233300f1893200d3a104a"
	uc08Model                    = "76373458a3dc008d611fbe2759c23c0aeb9221a3e33438c53d1f54bacfab9d63"
	pr1Model                     = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
	publishedRuntime             = "e2a017e6f0c296488bea405e69c0724c839ab89078bceb378e9bd5a032f14f7a"
	uc05Runtime                  = "0885b4bc3a21387d68f2c7a78fe069eafdf2393d6cd57d6e2ea50d82f5fc6794"
	uc05EsbuildRuntime           = "22eaccc021591e30fc1341e34166c105a596837546eb170e2f49737ce0556560"
	af0PreSDKRuntime             = "5f35f9ba71f8a9c76d97feaca60cef96ad4a78e7e73835bfa66ee6758b5f88f9"
	historicalRuntime            = "19dbf7d6aea879f76edb926166e9deb6e4793f85527c2ed716a990b64ca10432"
	pr1Runtime                   = "9961d40bf14f40d739771e6445a11f3307c2cea0151abe06a8b391e8fc7f6a1b"
	manifestDigest               = "c7bb70e7712af755244af3d30b0e27f493878a6a824268c44610cdd4994a7a10"
)

var esbuildModuleAdditions = map[string][]byte{
	"go.mod": []byte("\tgithub.com/evanw/esbuild v0.28.2\n"),
	"go.sum": []byte(
		"github.com/evanw/esbuild v0.28.2 h1:A2uETn4jrQTcXaT/shwTDTYBxDjl7fV7nXmUrJxfA2w=\n" +
			"github.com/evanw/esbuild v0.28.2/go.mod h1:D2vIQZqV/vIf/VRHtViaUtViZmG7o+kKmlBfVQuRi48=\n",
	),
}

type observerRequest map[string]any

type observerResponse struct {
	Value     json.RawMessage `json:"value"`
	Error     string          `json:"error"`
	ErrorType string          `json:"errorType"`
}

type observerMetadata struct {
	Manifest           string   `json:"manifest"`
	RuntimeDirectories []string `json:"runtimeDirectories"`
}

type verifier struct {
	root               string
	python             string
	script             string
	manifest           string
	runtimeDirectories []string
}

func newVerifier(t *testing.T) verifier {
	t.Helper()
	root := repositoryRoot(t)
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("python3 is required: %v", err)
	}
	client := verifier{
		root:   root,
		python: python,
		script: filepath.Join(root, "tests", "model", "runtimeinputs", "verifier_observation.py"),
	}
	data, err := client.call(t, observerRequest{"operation": "metadata"})
	if err != nil {
		t.Fatal(err)
	}
	var metadata observerMetadata
	if err := json.Unmarshal(data.Value, &metadata); err != nil {
		t.Fatalf("invalid verifier metadata: %v", err)
	}
	if metadata.Manifest == "" || len(metadata.RuntimeDirectories) == 0 {
		t.Fatal("verifier returned incomplete runtime metadata")
	}
	client.manifest = metadata.Manifest
	client.runtimeDirectories = metadata.RuntimeDirectories
	return client
}

func (client verifier) call(t *testing.T, request observerRequest) (observerResponse, error) {
	t.Helper()
	input, err := json.Marshal(request)
	if err != nil {
		return observerResponse{}, err
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, client.python, client.script)
	command.Dir = client.root
	command.Env = replaceEnvironment(os.Environ(), "PYTHONDONTWRITEBYTECODE", "1")
	command.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return observerResponse{}, fmt.Errorf("runtime verifier observation: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var response observerResponse
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		return observerResponse{}, fmt.Errorf("invalid runtime verifier data: %w: %s", err, stdout.String())
	}
	return response, nil
}

func (client verifier) reviewed(t *testing.T, root, model string) (map[string]string, string, string) {
	t.Helper()
	request := observerRequest{"operation": "reviewed", "root": root, "model": model}
	response, err := client.call(t, request)
	if err != nil {
		t.Fatal(err)
	}
	if response.Error != "" {
		return nil, response.Error, response.ErrorType
	}
	var sources map[string]string
	if err := json.Unmarshal(response.Value, &sources); err != nil {
		t.Fatalf("invalid reviewed runtime digests: %v", err)
	}
	return sources, "", ""
}

func (client verifier) fallback(t *testing.T, model string) string {
	t.Helper()
	response, err := client.call(t, observerRequest{"operation": "fallback", "model": model})
	if err != nil {
		t.Fatal(err)
	}
	var value string
	if err := json.Unmarshal(response.Value, &value); err != nil {
		t.Fatalf("invalid runtime pin result: %v", err)
	}
	return value
}

func (client verifier) pr1(t *testing.T, model string, metadata map[string]string, approved string) bool {
	t.Helper()
	response, err := client.call(t, observerRequest{
		"operation": "pr1", "model": model, "metadata": metadata, "approved": approved,
	})
	if err != nil {
		t.Fatal(err)
	}
	var value bool
	if err := json.Unmarshal(response.Value, &value); err != nil {
		t.Fatalf("invalid PR1 identity result: %v", err)
	}
	return value
}

func TestPublishedRuntimeAndUC05Aliases(t *testing.T) {
	client := newVerifier(t)
	old := filepath.Join(t.TempDir(), "runtime")
	copyPublished(t, client, old)
	copyPreviousValues(t, client.root, old)
	fixture := filepath.Join(client.root, "tests", "model", "runtime_fixtures", "uc05_esbuild")
	for name := range esbuildModuleAdditions {
		copyFile(t, filepath.Join(fixture, name+".txt"), filepath.Join(old, name))
	}
	if got := mustFingerprint(t, old, client.runtimeDirectories); got != uc05EsbuildRuntime {
		t.Fatalf("UC05 esbuild runtime fingerprint %s want %s", got, uc05EsbuildRuntime)
	}
	requireReviewed(t, client, old, uc05Model)
	requireRejected(t, client, old, uc05VerificationCleanupModel)
	for name, addition := range esbuildModuleAdditions {
		removeSingleAddition(t, filepath.Join(old, name), addition)
	}
	if got := mustFingerprint(t, old, client.runtimeDirectories); got != uc05Runtime {
		t.Fatalf("UC05 runtime fingerprint %s want %s", got, uc05Runtime)
	}
	for _, model := range []string{uc05Model, uc05VerificationCleanupModel} {
		requireReviewed(t, client, old, model)
		requireRejected(t, client, client.root, model)
	}
	requireRejected(t, client, old, publishedModel)
}

func TestModuleAndRuntimeByteChangesFailReviewedPin(t *testing.T) {
	client := newVerifier(t)
	mutations := []string{"go.mod", "src/Syseng/modelruntime/run.go", "src/Syseng/modelvalue/values.go"}
	if _, err := os.Stat(filepath.Join(client.root, "go.sum")); err == nil {
		mutations = append(mutations, "go.sum")
	}
	for _, relative := range mutations {
		t.Run(relative, func(t *testing.T) {
			copied := filepath.Join(t.TempDir(), "runtime")
			copyPublished(t, client, copied)
			path := filepath.Join(copied, filepath.FromSlash(relative))
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
			requireRejected(t, client, copied, publishedModel)
		})
	}
}

func TestRuntimePinUsesLegacyHashOnlyForItsExactModel(t *testing.T) {
	client := newVerifier(t)
	for _, test := range []struct{ model, want string }{
		{pr1Model, pr1Runtime},
		{publishedModel, publishedRuntime},
		{uc05Model, af0PreSDKRuntime},
		{uc05VerificationCleanupModel, af0PreSDKRuntime},
		{uc05EmitterCleanupModel, af0PreSDKRuntime},
		{uc05EmitterPreCleanupModel, af0PreSDKRuntime},
		{uc01UC02UC08Model, af0PreSDKRuntime},
		{uc02UC08Model, af0PreSDKRuntime},
		{uc08Model, af0PreSDKRuntime},
		{pr1Model[:len(pr1Model)-1] + "0", historicalRuntime},
	} {
		if got := client.fallback(t, test.model); got != test.want {
			t.Errorf("model %s runtime pin %s want %s", test.model, got, test.want)
		}
	}
}

func TestUC08ModelAndReviewedInputsCannotBeSwapped(t *testing.T) {
	client := newVerifier(t)
	copied := filepath.Join(t.TempDir(), "published")
	copyPublished(t, client, copied)
	wrongModel := publishedModel[:len(publishedModel)-1] + "0"
	if strings.HasSuffix(publishedModel, "0") {
		wrongModel = publishedModel[:len(publishedModel)-1] + "1"
	}
	if got := client.fallback(t, wrongModel); got != historicalRuntime {
		t.Fatalf("unknown model runtime pin %s want %s", got, historicalRuntime)
	}
	requireRejected(t, client, copied, wrongModel)

	old := filepath.Join(t.TempDir(), "legacy")
	copyRuntimeInputs(t, client.root, old, client.runtimeDirectories)
	copyAF0ModuleInputs(t, client.root, old)
	if got := mustFingerprint(t, old, client.runtimeDirectories); got != af0PreSDKRuntime {
		t.Fatalf("AF0 runtime fingerprint %s want %s", got, af0PreSDKRuntime)
	}
	requireRejected(t, client, old, publishedModel)
	reviewed, message, errorType := client.reviewed(t, old, uc05Model)
	if message != "" || errorType != "" {
		t.Fatalf("UC05 runtime was rejected: %s %s", errorType, message)
	}
	if _, ok := reviewed["go.mod"]; !ok {
		t.Fatal("reviewed UC05 runtime omitted go.mod")
	}
	cleanup, message, errorType := client.reviewed(t, old, uc05VerificationCleanupModel)
	if message != "" || errorType != "" {
		t.Fatalf("UC05 cleanup runtime was rejected: %s %s", errorType, message)
	}
	if !maps.Equal(cleanup, reviewed) {
		t.Fatal("UC05 aliases returned different reviewed runtime bytes")
	}
	requireRejected(t, client, old, wrongModel)
}

func TestPR1ScopeRequiresExactModelAndDispositionHashes(t *testing.T) {
	client := newVerifier(t)
	disposition := map[string]string{"approvedModelSha256": pr1Model}
	if !client.pr1(t, pr1Model, disposition, pr1Model) {
		t.Fatal("accepted PR1 disposition for the exact model")
	}
	if client.pr1(t, publishedModel, disposition, pr1Model) {
		t.Fatal("accepted a different model for PR1")
	}
	if client.pr1(t, pr1Model, map[string]string{"approvedModelSha256": publishedModel}, pr1Model) {
		t.Fatal("accepted a different disposition model")
	}
}

func copyPublished(t *testing.T, client verifier, target string) {
	t.Helper()
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(client.root, client.manifest))
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(manifest)
	if hex.EncodeToString(digest[:]) != manifestDigest {
		t.Fatal("reviewed runtime manifest bytes changed")
	}
	var data struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(manifest, &data); err != nil || data.Model != publishedModel {
		t.Fatalf("manifest model %s, err %v", data.Model, err)
	}
	copyRuntimeInputs(t, client.root, target, client.runtimeDirectories)
	fixture := filepath.Join(client.root, "tests", "model", "runtime_fixtures", "uc05_esbuild")
	for name, addition := range esbuildModuleAdditions {
		data, err := os.ReadFile(filepath.Join(fixture, name+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Count(data, addition) != 1 {
			t.Fatalf("fixture %s does not contain exactly one esbuild addition", name)
		}
		clean := bytes.Replace(data, addition, nil, 1)
		if err := os.WriteFile(filepath.Join(target, name), clean, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if got := mustFingerprint(t, target, client.runtimeDirectories); got != publishedRuntime {
		t.Fatalf("published runtime fingerprint %s want %s", got, publishedRuntime)
	}
	requireReviewed(t, client, target, publishedModel)
}

func copyRuntimeInputs(t *testing.T, source, target string, directories []string) {
	t.Helper()
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	copyFile(t, filepath.Join(source, "go.mod"), filepath.Join(target, "go.mod"))
	if _, err := os.Lstat(filepath.Join(source, "go.sum")); err == nil {
		copyFile(t, filepath.Join(source, "go.sum"), filepath.Join(target, "go.sum"))
	}
	for _, directory := range directories {
		if err := copyTree(filepath.Join(source, filepath.FromSlash(directory)), filepath.Join(target, filepath.FromSlash(directory))); err != nil {
			t.Fatal(err)
		}
	}
}

func copyTree(source, target string) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	for _, entry := range entries {
		from, to := filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name())
		info, err := os.Stat(from)
		if err != nil {
			return err
		}
		if info.IsDir() {
			if err := copyTree(from, to); err != nil {
				return err
			}
		} else if info.Mode().IsRegular() {
			data, err := os.ReadFile(from)
			if err != nil {
				return err
			}
			if err := os.WriteFile(to, data, info.Mode().Perm()); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyPreviousValues(t *testing.T, root, target string) {
	t.Helper()
	copyFile(t, filepath.Join(root, "tests", "model", "runtime_fixtures", "before_optional_enum", "values.go.txt"), filepath.Join(target, "src", "Syseng", "modelvalue", "values.go"))
}

func copyAF0ModuleInputs(t *testing.T, root, target string) {
	t.Helper()
	copyPreviousValues(t, root, target)
	fixture := filepath.Join(root, "tests", "model", "runtime_fixtures", "af0_pre_sdk")
	for _, name := range []string{"go.mod", "go.sum"} {
		copyFile(t, filepath.Join(fixture, name), filepath.Join(target, name))
	}
}

func copyFile(t *testing.T, source, target string) {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func runtimeFingerprint(root string, directories []string) (string, error) {
	paths := []string{filepath.Join(root, "go.mod")}
	if _, err := os.Lstat(filepath.Join(root, "go.sum")); err == nil {
		paths = append(paths, filepath.Join(root, "go.sum"))
	}
	for _, directory := range directories {
		base := filepath.Join(root, filepath.FromSlash(directory))
		err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if info.Mode().IsRegular() {
				paths = append(paths, path)
			}
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	slices.Sort(paths)
	fingerprint := sha256.New()
	for _, path := range paths {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return "", err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		content := sha256.Sum256(data)
		fingerprint.Write([]byte(filepath.ToSlash(relative)))
		fingerprint.Write([]byte{0})
		fingerprint.Write(content[:])
	}
	return hex.EncodeToString(fingerprint.Sum(nil)), nil
}

func mustFingerprint(t *testing.T, root string, directories []string) string {
	t.Helper()
	fingerprint, err := runtimeFingerprint(root, directories)
	if err != nil {
		t.Fatal(err)
	}
	return fingerprint
}

func removeSingleAddition(t *testing.T, path string, addition []byte) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(data, addition) != 1 {
		t.Fatalf("%s has %d reviewed module additions, want 1", path, bytes.Count(data, addition))
	}
	if err := os.WriteFile(path, bytes.Replace(data, addition, nil, 1), 0644); err != nil {
		t.Fatal(err)
	}
}

func requireReviewed(t *testing.T, client verifier, root, model string) {
	t.Helper()
	sources, message, errorType := client.reviewed(t, root, model)
	if message != "" || errorType != "" {
		t.Fatalf("runtime was rejected (%s): %s", errorType, message)
	}
	if _, ok := sources["go.mod"]; !ok {
		t.Fatal("reviewed runtime omitted go.mod")
	}
}

func requireRejected(t *testing.T, client verifier, root, model string) {
	t.Helper()
	_, message, errorType := client.reviewed(t, root, model)
	if errorType != "ValueError" || !strings.Contains(message, "reviewed Go runtime fingerprint") {
		t.Fatalf("runtime error %s %q did not reject the reviewed fingerprint", errorType, message)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate runtime input tests")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "../../.."))
}

func replaceEnvironment(env []string, name, value string) []string {
	prefix := name + "="
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			result = append(result, entry)
		}
	}
	return append(result, prefix+value)
}
