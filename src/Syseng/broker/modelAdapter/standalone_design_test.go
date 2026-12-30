package modeladapter_test

import (
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

func TestValidateStandaloneDesignRejectsInvalidSourceSets(t *testing.T) {
	valid := func(path string) bc.SourceFile {
		return bc.SourceFile{Path: path, Contents: "package UC01 { part def Draft; }"}
	}
	cases := []struct {
		name  string
		files []bc.SourceFile
	}{
		{name: "missing"},
		{name: "missing path", files: []bc.SourceFile{{Contents: "package UC01 { part def Draft; }"}}},
		{name: "empty", files: []bc.SourceFile{{Path: "model/UC01.sysml", Contents: " \n"}}},
		{name: "unsafe", files: []bc.SourceFile{{Path: "../UC01.sysml", Contents: "package UC01 { part def Draft; }"}}},
		{name: "case collision", files: []bc.SourceFile{valid("model/UC01.sysml"), valid("model/uc01.SYSML")}},
		{name: "normalized collision", files: []bc.SourceFile{valid("model//UC01.sysml"), valid("model/UC01.sysml")}},
	}
	for _, test := range cases {
		findings, err := modeladapter.ValidateStandaloneDesign(context.Background(), "", t.TempDir(), test.files)
		if err != nil || len(findings) == 0 {
			t.Errorf("%s: findings=%v err=%v", test.name, findings, err)
		}
	}
}

func TestValidateStandaloneDesignReturnsWorkerErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := modeladapter.ValidateStandaloneDesign(ctx, "", t.TempDir(), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled validation error = %v", err)
	}
	timedOut, stop := context.WithTimeout(context.Background(), 0)
	defer stop()
	if _, err := modeladapter.ValidateStandaloneDesign(timedOut, "", t.TempDir(), nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timed out validation error = %v", err)
	}
	files := []bc.SourceFile{{Path: "model/UC01.sysml", Contents: "package UC01 { part def Draft; }"}}
	if _, err := modeladapter.ValidateStandaloneDesign(context.Background(), "", t.TempDir(), files); err == nil {
		t.Fatal("missing pinned executable was accepted")
	}
}

func TestValidateStandaloneDesignUsesPinnedWorker(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || os.Getenv("SYSML") == "" {
		t.Skip("requires the pinned macOS arm64 OpenSysML worker")
	}
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	for _, test := range []struct {
		name    string
		file    bc.SourceFile
		invalid bool
	}{
		{name: "early draft without architecture checks", file: bc.SourceFile{Path: "Draft.sysml", Contents: "package Example { part def A; port def P; dependency missing from A to P; }"}},
		{name: "valid ordered sources", file: bc.SourceFile{Path: "draft/UC01_design.sysml", Contents: "package DraftUC01 { part def NewDesign; }"}},
		{name: "rejected source", file: bc.SourceFile{Path: "draft/rejected.sysml", Contents: "package Broken { part def } sensitive-canary-token"}, invalid: true},
	} {
		files := []bc.SourceFile{{Path: "approved/UC01_base.sysml", Contents: "package ApprovedUC01 { part def Existing; }"}, test.file}
		findings, err := modeladapter.ValidateStandaloneDesign(context.Background(), os.Getenv("SYSML"), t.TempDir(), files)
		if err != nil || (len(findings) > 0) != test.invalid {
			t.Fatalf("%s: findings=%v err=%v", test.name, findings, err)
		}
		if test.invalid {
			text := strings.Join(findings, "\n")
			if !strings.Contains(text, "rejected.sysml:1:") || strings.Contains(text, "(code unknown)") || !strings.Contains(text, "(code ") {
				t.Fatalf("rejected source lacked its location or diagnostic code: %v", findings)
			}
			if strings.Contains(text, "sensitive-canary-token") {
				t.Fatalf("diagnostic exposed source text: %v", findings)
			}
		}
	}
}
