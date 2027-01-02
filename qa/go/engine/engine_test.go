// J-001: the engine's command line, one-shot and as a sidecar, through the private stream-dev entry on a scratch folder
// with no key store. It never opens the owner's data or keys.
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/installed"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
)

const engineName = "stream-engine"

func TestMain(m *testing.M) {
	flag.Parse()
	journeys.RefuseTimeout(streamapp.Arm)
	os.Exit(m.Run())
}

// appVersion is the version every manifest of the app shares (a Rust invariant test holds them together).
func appVersion(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Version string `json:"version"`
	}
	if err = json.Unmarshal(raw, &manifest); err != nil || manifest.Version == "" {
		t.Fatalf("package.json names no version: %v", err)
	}
	return manifest.Version
}

func TestEngine(t *testing.T) {
	journeys.Gate(t, streamapp.Arm, "the private engine entry was not asked for")
	exe, err := streamapp.DevEntry()
	if err != nil {
		t.Fatal(err)
	}
	version := appVersion(t)
	// The entry takes only a folder of this name, in the temporary folder, that holds the marker.
	scratch, err := os.MkdirTemp("", "stream-qa-engine-")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(scratch, ".stream-qa-engine"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stopped := true
	t.Cleanup(func() {
		if !stopped || t.Failed() {
			t.Logf("scratch folder kept: %s", scratch)
			return
		}
		if err := os.RemoveAll(scratch); err != nil {
			t.Error(err)
		}
	})
	data := filepath.Join(scratch, "data")
	private := func(args ...string) []string { return append([]string{"--qa-engine", scratch}, args...) }

	// run is one one-shot command and the exit code it must end with.
	run := func(want int, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, exe, private(args...)...).Output()
		code := 0
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			code = exit.ExitCode()
		}
		if code != want {
			t.Fatalf("CLI %v: exit %d, want %d", args, code, want)
		}
		return out
	}
	cli := func(want int, args ...string) map[string]any {
		t.Helper()
		var reply map[string]any
		if err := json.Unmarshal(run(want, args...), &reply); err != nil {
			t.Fatalf("CLI %v: %v", args, err)
		}
		return reply
	}
	healthy := func(who string, reply map[string]any) {
		t.Helper()
		reported, _ := reply["app_data"].(string)
		if reply["ok"] != true || reply["version"] != version || filepath.Clean(reported) != data {
			t.Fatalf("%s doctor did not report the version and the scratch data folder", who)
		}
	}

	healthy("CLI", cli(0, "doctor"))
	if echo := cli(0, "echo", "--input", `{"n":1,"s":"kept"}`); echo["n"] != float64(1) || echo["s"] != "kept" {
		t.Fatal("CLI echo changed its input")
	}
	unknown, _ := cli(2, "frobnicate")["error"].(map[string]any)
	if unknown["code"] != "unknown_command" {
		t.Fatal("an unknown command was not refused with unknown_command")
	}
	contract := cli(0, "contract")
	if contract["schema"] != "rightkit-agent-tools/app-contract/1" || contract["contract_version"] != float64(2) {
		t.Fatal("the CLI contract changed")
	}
	// Malformed input is a usage error; its answer need not be JSON.
	run(2, "echo", "--input", "{not json")

	stopped = false
	engine, err := installed.StartTestEngine(t, installed.EngineOptions{Program: exe, Args: private()})
	if err != nil {
		t.Fatalf("start the sidecar: %v", err)
	}
	t.Cleanup(func() {
		record, err := engine.Stop(installed.StopOptions{Reason: "journey finished", NoBrowser: true})
		if err != nil || !record.Clean() {
			t.Errorf("the sidecar did not stop cleanly: %v", err)
			return
		}
		stopped = true
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	hello, err := engine.Hello(ctx)
	if err != nil || hello.Engine != engineName || hello.Version != version {
		t.Fatalf("sidecar hello: %v", err)
	}
	call := func(method string, params any) map[string]any {
		t.Helper()
		raw, err := engine.Call(ctx, method, params)
		if err != nil {
			t.Fatalf("sidecar %s: %v", method, err)
		}
		var reply map[string]any
		if err = json.Unmarshal(raw, &reply); err != nil {
			t.Fatalf("sidecar %s: %v", method, err)
		}
		return reply
	}
	healthy("sidecar", call("doctor", map[string]any{}))
	if echo := call("echo", map[string]any{"n": 1, "s": "kept"}); echo["n"] != float64(1) || echo["s"] != "kept" {
		t.Fatal("sidecar echo changed its input")
	}

	// Each check has its own scratch folder and, where it needs one, its own sidecar.
	for _, check := range []struct {
		name string
		run  func(*testing.T, string)
	}{
		{"history", historyIsStrippedHTTPSOnlyDeduplicatedNewestFirst},
		{"watchlist", watchlistRoundTripsAndKeepsOnlyHTTPSPosters},
		{"progress", progressResumesOnlyUnfinishedTitles},
		{"finished latest episode", aFinishedLatestEpisodeKeepsTheTitleOffTheList},
		{"watched", watchedIsCountedOnceAndCanBeChanged},
		{"invalid video ids", invalidVideoIDsLeaveWatchedAndProgressUnchanged},
		{"add-on texts", addonTextsAreShownBoundedAndPlain},
		{"add-on addresses", addonAddressesAreValidated},
		{"refused request", aRefusedRequestDoesNotRepeatTheAddress},
		{"stored account key", aStoredKeyWithNoKeyStoreLastsOneRunAndLeavesTheRecord},
		{"streams", listedStreamsHaveOpaqueIDsAndNoAddresses},
		{"cinemeta", cinemetaTitlesEpisodesAndSearch},
		{"legacy data", legacyDataMigratesOnce},
		{"legacy data in use", legacyDataIsNotCopiedWhileTheOldAppRuns},
		{"current settings", legacyDataNeverOverwritesCurrentSettings},
		{"credentials", credentialsMigrateOnceAndSignOutSurvives},
		{"credentials already migrated", anAlreadyMigratedProfileNeverReadsLegacyKeys},
		{"credentials pending", credentialsStayPendingWhileTheStoreFails},
		{"webkit", webkitStoresMigrateOnceAndClearedStaysEmpty},
		{"webkit already migrated", anAlreadyMigratedProfileNeverRestoresAClearedStore},
	} {
		t.Run(check.name, func(t *testing.T) { check.run(t, exe) })
	}
}
