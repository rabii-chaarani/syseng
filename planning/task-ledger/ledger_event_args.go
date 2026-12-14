package main

import (
	"flag"
	"fmt"
)

func (r *request) configureCommand(set *flag.FlagSet, args []string) ([]string, error) {
	switch r.command {
	case "audit", "reconcile":
		set.StringVar(&r.approvedRoot, "approved-root", "", "checkout matching the original approved model digest")
		set.StringVar(&r.root, "root", "", "authoritative checkout")
		if r.command == "reconcile" {
			set.StringVar(&r.expect, "expect", "", "audit revision")
		}
	case "delivery":
		if len(args) == 0 {
			return nil, fmt.Errorf("supply draft, merge or release")
		}
		r.stage, args = args[0], args[1:]
		set.StringVar(&r.task, "task", "", "scope")
		set.StringVar(&r.head, "head", "", "candidate commit")
		set.StringVar(&r.base, "base", "", "base commit")
		set.StringVar(&r.evidence, "evidence", "", "JSON receipt")
	default:
		return r.configureTask(set, args)
	}
	return args, nil
}
