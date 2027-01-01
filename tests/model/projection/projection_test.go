package main

import (
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLivePins(t *testing.T) {
	for _, path := range []string{public, broker} {
		source, err := os.ReadFile(filepath.Join("../../..", path))
		if err != nil {
			t.Fatal(err)
		}
		if err := validatePin(path, string(source)); err != nil {
			t.Fatal(err)
		}
		if err := validatePin(path, string(source)+" "); err == nil || !strings.Contains(err.Error(), path) {
			t.Fatal("unprotected", path, err)
		}
	}
}
func TestUC12Projection(t *testing.T) {
	gofmt, err := exec.LookPath("gofmt")
	if err != nil {
		goBin := os.Getenv("GO")
		if goBin == "" {
			t.Fatal(err)
		}
		gofmt = filepath.Join(filepath.Dir(goBin), "gofmt"+filepath.Ext(goBin))
	}
	m, err := readManifest("../../..")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("../../..", broker))
	if err != nil {
		t.Fatal(err)
	}
	live := string(data)
	revision := "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
	template := "// Model SHA-256: " + revision + "\n" + live + "\n// EditEvidence represents next.\n"
	verify := func(value string) error {
		return checkTransport(gofmt, broker, value, template, revision, m.Files[broker])
	}
	if err := verify(live); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{{"UseCaseId", "UseCaseChanged"}, {"completedBaseScope,omitempty", "completedBaseScope"}, {"BaseGraphGeneration", "OtherGeneration"}} {
		bad := strings.ReplaceAll(live, change[0], change[1])
		if bad == live || verify(bad) == nil {
			t.Fatal("undetected change", change)
		}
	}
}

func TestFinalProjection(t *testing.T) {
	status := "// StandaloneDesignStatus represents Status.\ntype StandaloneDesignStatus string\n"
	owners := "// UC01Decision represents Decision.\ntype UC01Decision string\n// UC01FinalOffer represents Offer.\ntype UC01FinalOffer string\n// UC01FeedbackKind represents Kind.\ntype UC01FeedbackKind string\n"
	standalone := "// Model SHA-256: current\n" + status +
		"// DesignReply represents Reply.\ntype DesignReply struct { Result UC01Outcome }\n" + owners +
		"// DecideReviewOffer represents Offer.\ntype DecideReviewOffer struct { Kind UC01FeedbackKind }\n" +
		"// ReviewReceipt represents Receipt.\ntype ReviewReceipt struct { Offer UC01FinalOffer }\n" +
		"// UC01FinalConfirmation represents Confirmation.\ntype UC01FinalConfirmation struct { Decision UC01Decision }\n"
	product := "// Base model SHA-256: base\n// UC01 final review projection SHA-256: current\n" + status +
		"// DesignReply represents Reply.\ntype DesignReply struct { Result contractbase.UC01Outcome }\n" +
		"// DecideReviewOffer represents Offer.\ntype DecideReviewOffer struct { Kind contractsSysengBrokerDesignControl.UC01FeedbackKind }\n" +
		"// ReviewReceipt represents Receipt.\ntype ReviewReceipt struct { Offer contractsSysengBrokerDesignControl.UC01FinalOffer }\n" +
		"// UC01FinalConfirmation represents Confirmation.\ntype UC01FinalConfirmation struct { Decision contractsSysengBrokerDesignControl.UC01Decision }\n"
	if err := checkFinal(standalone, product, owners, "base", "current"); err != nil {
		t.Fatal(err)
	}
	gui := strings.Replace(standalone, "SHA-256: current", "SHA-256: "+revpin.WorkspaceInterfaces, 1)
	gui = strings.Replace(gui, "struct { Offer", "struct { Settings *ApprovalSettings `json:\"settings,omitempty\"` Offer", 1)
	installed := strings.Replace(product, "projection SHA-256: current", "projection SHA-256: "+revpin.Installed, 1)
	if err := checkFinal(gui, installed, owners, "base", revpin.WorkspaceInterfaces); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{{"Offer UC01FinalOffer", "Offer string"}, {"settings,omitempty", "settings"}, {"Settings *", "Other string Settings *"}} {
		bad := strings.Replace(gui, change[0], change[1], 1)
		if bad == gui || checkFinal(bad, installed, owners, "base", revpin.WorkspaceInterfaces) == nil {
			t.Error("accepted modified receipt", change)
		}
	}
	for _, name := range []string{"StandaloneDesignStatus", "DesignReply", "UC01Decision", "UC01FinalOffer", "UC01FeedbackKind", "DecideReviewOffer", "ReviewReceipt", "UC01FinalConfirmation", "Model SHA-256"} {
		bad := strings.Replace(standalone, "// "+name, "// "+name+"Changed", 1)
		if checkFinal(bad, product, owners, "base", "current") == nil {
			t.Error(name)
		}
	}
}

func TestStandaloneInputs(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".opensysml-go.json")
	for input, want := range map[string]string{"a\r\nb\rc\n": "a\nb\nc\n", "\xff": ""} {
		if err := os.WriteFile(file, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readText(file)
		if got != want || (err != nil) != (want == "") {
			t.Fatal(got, err)
		}
	}
	if err := os.WriteFile(file, []byte(`{"Model":"m"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readManifest(dir); err == nil {
		t.Fatal("accepted mis-cased model")
	}
}
