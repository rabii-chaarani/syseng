package verification_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func uc05CheckRustFeatureGate(t *testing.T, files []brokercontracts.SourceFile, truth string) {
	t.Helper()
	lib := "pub mod feature_gate { pub mod logic { pub mod adapter; pub mod gate; } }\n" +
		"#[test]\nfn truth_table() {\n    use feature_gate::logic::gate::gate;\n" +
		"    assert_eq!([gate(false,false), gate(false,true), gate(true,false), gate(true,true)], [" + truth + "]);\n}\n"

	uc05CheckRustCrate(t, files, lib)
}

func uc05CheckRustCrate(t *testing.T, files []brokercontracts.SourceFile, lib string) {
	t.Helper()
	bin := os.Getenv("SYSENG_UC05_RUST_BIN")
	if bin == "" {
		return
	}
	if os.Getenv("CARGO_TARGET_DIR") == "" {
		t.Fatal("set CARGO_TARGET_DIR to the isolated UC05 build target")
	}
	root := t.TempDir()
	filesRoot := filepath.Join(root, "src")
	uc05WriteArtifacts(t, filesRoot, files)
	uc05WriteCompilerFixture(t, root, "Cargo.toml", "[package]\nname = \"uc05_fixture\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	uc05WriteCompilerFixture(t, filesRoot, "lib.rs", lib)
	for _, file := range files {
		uc05CompilerCommand(t, root, filepath.Join(bin, "rustfmt"), "--check", filepath.Join(filesRoot, file.Path))
	}
	uc05CompilerCommand(t, root, filepath.Join(bin, "cargo"), "test", "--offline")
}

func uc05CheckScriptFeatureGate(t *testing.T, language string, files []brokercontracts.SourceFile, truth string) {
	t.Helper()
	node, tsc := os.Getenv("SYSENG_UC05_NODE"), os.Getenv("SYSENG_UC05_TSC")
	if node == "" && tsc == "" {
		return
	}
	if node == "" || tsc == "" {
		t.Fatal("the scripting qualification requires both pinned Node and TypeScript")
	}
	root := t.TempDir()
	uc05WriteArtifacts(t, root, files)
	uc05WriteCompilerFixture(t, root, "package.json", "{\"type\":\"module\"}\n")
	t.Run("compiled truth table", func(t *testing.T) {
		runtimeUse := "./feature_gate/app/use.mjs"
		if language == "TypeScript" {
			uc05CompilerCommand(t, root, node, tsc, "--strict", "--module", "NodeNext", "--target", "ES2022",
				"--rootDir", ".", "--outDir", "compiled", "feature_gate/app/use.ts", "feature_gate/logic/adapt.ts")
			runtimeUse = "./compiled/feature_gate/app/use.js"
		}
		uc05CompilerCommand(t, root, node, "--input-type=module", "-e",
			"import assert from 'node:assert/strict'; import {use} from '"+runtimeUse+"';"+
				"assert.deepEqual([[false,false],[false,true],[true,false],[true,true]].map(pair=>use(...pair)),"+truth+");")
	})
	if language == "JavaScript" {
		uc05WriteCompilerFixture(t, root, "consumer.mts", "import {use} from './feature_gate/app/use.mjs';\n"+
			"const observed: boolean = use(true, false);\n// @ts-expect-error the model requires a Boolean parameter\nuse(1, false);\n")
		uc05CompilerCommand(t, root, node, tsc, "--strict", "--module", "NodeNext", "--target", "ES2022", "--noEmit", "consumer.mts")
	}
}

func uc05WriteArtifacts(t *testing.T, root string, files []brokercontracts.SourceFile) {
	t.Helper()
	for _, file := range files {
		uc05WriteCompilerFixture(t, root, file.Path, file.Contents)
	}
}

func uc05WriteCompilerFixture(t *testing.T, root, relative, contents string) {
	t.Helper()
	if !filepath.IsLocal(relative) {
		t.Fatalf("compiler fixture path is not local: %q", relative)
	}
	file := filepath.Join(root, relative)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func uc05CompilerCommand(t *testing.T, dir, executable string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), executable, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", executable, args, err, output)
	}
	t.Logf("%s %v\n%s", executable, args, output)
}
