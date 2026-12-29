package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGatesRequireEachPass(t *testing.T) {
	counts := map[string]int{"results": 19, "m5": 21, "review": 12, "worker": 13, "enroll": 7, "artifacts": 15}
	for name, want := range counts {
		t.Run(name, func(t *testing.T) {
			keys := gates[name].required
			if len(keys) != want {
				t.Fatalf("got %d required events, want %d", len(keys), want)
			}
			var rows []string
			for _, key := range keys {
				pkg, test, ok := strings.Cut(key, " ")
				if !ok {
					pkg, test = "example", key
				}
				data, err := json.Marshal(map[string]string{"Action": "pass", "Test": test, "Package": pkg})
				if err != nil {
					t.Fatal(err)
				}
				rows = append(rows, string(data))
			}
			stream := strings.Join(rows, "\n")
			if err := check(name, strings.NewReader(stream)); err != nil {
				t.Fatal(err)
			}
			for _, row := range rows {
				skipped := strings.Replace(stream, row, strings.Replace(row, `"pass"`, `"skip"`, 1), 1)
				if check(name, strings.NewReader(skipped)) == nil {
					t.Errorf("credited skipped %s", row)
				}
			}
			if name == "results" && check(name, strings.NewReader(strings.Replace(stream, "github.com", "wrong", 1))) == nil {
				t.Fatal("credited foreign package")
			}
			for _, field := range []string{"Action", "Package", "Test"} {
				if field == "Package" && name != "results" {
					continue
				}
				aliased := strings.Replace(stream, field, strings.ToLower(field), 1)
				if check(name, strings.NewReader(aliased)) == nil {
					t.Errorf("credited lowercase %s", field)
				}
			}
			if check(name, strings.NewReader(stream+"\n"+`{"Action":"pass","Package":"example","Test":[]}`)) == nil {
				t.Fatal("accepted array as test name")
			}
			if check(name, strings.NewReader(stream+"\n{")) == nil {
				t.Fatal("accepted incomplete JSON")
			}
		})
	}
}
