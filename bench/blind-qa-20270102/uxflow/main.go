// uxflow turns approved user flows (JSON) into Go journeys for RightKit's qa-journeys runner.
//
//	uxflow freeze REPO REV INPUT OUT            copy the allowed UX documents of one revision and hash them
//	uxflow check  FLOWS BLIND                   validate flows.json against the schema, the rules and its quotes
//	uxflow gen    FLOWS BLIND BINDINGS OUT      write the Go journeys, journeys.toml, index.json, flows.html and PRODUCT-UX.md
//	uxflow audit  TRANSCRIPT FOLDER...          list what a blind agent opened outside its folders
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(a []string) error {
	switch {
	case len(a) == 5 && a[0] == "freeze":
		return freeze(a[1], a[2], a[3], a[4])
	case len(a) == 3 && a[0] == "check":
		d, bad, err := load(a[1], a[2])
		if err != nil {
			return err
		}
		if len(bad) > 0 {
			return fmt.Errorf("%s\n%d problems", strings.Join(bad, "\n"), len(bad))
		}
		held := 0
		count := map[string]int{}
		for _, f := range d.Flows {
			count[f.Status]++
			if f.Status == "current" && (f.Hold != "" || len(d.missing(f)) > 0) {
				held++
			}
		}
		fmt.Printf("ok: %d requirements, %d flows (current %d, of them held %d; pending %d; unresolved %d)\n",
			len(d.Requirements), len(d.Flows), count["current"], held, count["pending"], count["unresolved"])
		return nil
	case len(a) == 5 && a[0] == "gen":
		return generate(a[1], a[2], a[3], a[4])
	case len(a) >= 3 && a[0] == "audit":
		return audit(a[1], a[2:])
	}
	return fmt.Errorf("usage: uxflow freeze REPO REV INPUT OUT | check FLOWS BLIND | gen FLOWS BLIND BINDINGS OUT | audit TRANSCRIPT FOLDER...")
}
