// Package ux holds Stream's user-flow journeys. flows_gen_test.go is generated from flows.json by uxflow; the other files
// are the same for every flow.
package ux

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
	"github.com/bogusyogi/rightkit/qa/go/rightctl"
)

var suite *rightctl.Suite

func refuse(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func TestMain(m *testing.M) {
	flag.Parse()
	journeys.RefuseTimeout(streamapp.Arm)
	if !journeys.Armed(streamapp.Arm) {
		os.Exit(m.Run())
	}
	exe, err := streamapp.DevEntry()
	refuse(err)
	ctl, err := streamapp.File("RIGHTCTL")
	refuse(err)
	evidence, err := streamapp.Folder("STREAM_QA_EVIDENCE")
	refuse(err)
	// Paths only. The runner compares them as text with the tester's own folder and never opens them: this needs a
	// RightKit that holds "QA never touches the owner's data" (bogusyogi/rightkit#4058). An older one hashes them.
	owner, err := streamapp.OwnerDocuments()
	refuse(err)
	temp, err := os.MkdirTemp("", "stream-ux-suite-")
	refuse(err)
	root, err := filepath.EvalSymlinks(temp)
	refuse(err)
	suite = rightctl.NewSuite(rightctl.Config{
		App: "stream", RightCtl: ctl, AppExe: exe, EvidenceRoot: evidence, Window: "main", SuiteRoot: root,
		Isolation: &rightctl.Isolation{OwnerRoots: owner, ScratchRoots: []string{root}},
	})
	code := suite.Run(m)
	if code == 0 {
		refuse(os.RemoveAll(root))
	}
	os.Exit(code)
}
