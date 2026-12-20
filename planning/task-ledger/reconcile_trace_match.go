package main

import (
	"strings"
)

func (trace modelTrace) matched(tables, routes map[string]bool) bool {
	occurrence := strings.Join(trace.Occurrence, "/")
	symbol := trace.Symbol
	if trace.Kind == "action" && strings.HasPrefix(symbol, "Run") {
		symbol = "TableWorkflow" + strings.TrimPrefix(symbol, "Run")
	}
	mapped := tables[occurrence+"/"+trace.Path+"/"+symbol]
	if trace.Kind == "lifecycle" {
		mapped = routes[occurrence+"/"+trace.Model]
	}
	return mapped && trace.Symbol != "" && occurrence != ""
}
