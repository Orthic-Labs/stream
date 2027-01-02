// The one-time migrations from the pre-rename app, through `stream-dev --qa-migrate` on a scratch folder. Its key store is
// plain files under that folder; no OS store and no user folder is touched.
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var legacyAccounts = []string{"device-id", "tmdb-api-key", "stremio-account"}

// migrate runs one step. A step that succeeds answers {migrated, credentialsPending}; a refused one exits 1, answers
// {credentialsPending} and says why on stderr.
func migrate(t *testing.T, exe, scratch, step string, refused bool) (map[string]any, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var stderr strings.Builder
	command := exec.CommandContext(ctx, exe, "--qa-migrate", scratch, step)
	command.Stderr = &stderr
	out, err := command.Output()
	code, want := 0, 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	if refused {
		want = 1
	}
	if code != want {
		t.Fatalf("migrate %s: exit %d, want %d: %s", step, code, want, stderr.String())
	}
	var reply map[string]any
	if err = json.Unmarshal(out, &reply); err != nil {
		t.Fatalf("migrate %s: %v", step, err)
	}
	return reply, stderr.String()
}

func legacyDataMigratesOnce(t *testing.T, exe string) {
	scratch := newScratch(t)
	orthic := filepath.Join(scratch, "Orthic Labs")
	legacy, current := filepath.Join(orthic, "playright", "data"), filepath.Join(orthic, "stream", "data")
	writeFile(t, filepath.Join(legacy, "settings.json"), `{"version":1}`)
	writeFile(t, filepath.Join(legacy, "profiles", "youtube", "state"), "signed-in")
	if reply, _ := migrate(t, exe, scratch, "legacy", false); reply["migrated"] != true {
		t.Fatalf("first run: %v", reply)
	}
	if readFile(t, filepath.Join(current, "settings.json")) != `{"version":1}` ||
		readFile(t, filepath.Join(current, "profiles", "youtube", "state")) != "signed-in" {
		t.Fatal("the data was not carried over")
	}
	if !exists(t, filepath.Join(legacy, "settings.json")) {
		t.Fatal("the legacy data was not left in place")
	}
	for _, marker := range []string{"credentials.pending", "webkit.pending"} {
		if !exists(t, filepath.Join(current, "migrations", marker)) {
			t.Fatalf("%s was not armed", marker)
		}
	}
	if reply, _ := migrate(t, exe, scratch, "legacy", false); reply["migrated"] != false {
		t.Fatalf("second run: %v", reply)
	}
}

func legacyDataIsNotCopiedWhileTheOldAppRuns(t *testing.T, exe string) {
	scratch := newScratch(t)
	orthic := filepath.Join(scratch, "Orthic Labs")
	copied := filepath.Join(orthic, "stream", "data", "library.db")
	writeFile(t, filepath.Join(orthic, "playright", "data", "library.db"), "live-wal")
	_, why := migrate(t, exe, scratch, "legacy-running", true)
	if !strings.Contains(why, "PlayRight is running") && !strings.Contains(why, "cannot verify legacy playright is closed") {
		t.Fatalf("refused for another reason: %s", why)
	}
	if exists(t, copied) {
		t.Fatal("data was copied while the old app ran")
	}
	if reply, _ := migrate(t, exe, scratch, "legacy", false); reply["migrated"] != true || !exists(t, copied) {
		t.Fatalf("after the old app ended: %v", reply)
	}
}

func legacyDataNeverOverwritesCurrentSettings(t *testing.T, exe string) {
	scratch := newScratch(t)
	orthic := filepath.Join(scratch, "Orthic Labs")
	settings := filepath.Join(orthic, "stream", "data", "settings.json")
	writeFile(t, filepath.Join(orthic, "playright", "data", "settings.json"), "old")
	writeFile(t, settings, "new")
	if reply, _ := migrate(t, exe, scratch, "legacy", false); reply["migrated"] != false || readFile(t, settings) != "new" {
		t.Fatalf("current settings: %v", reply)
	}
}

func credentialsMigrateOnceAndSignOutSurvives(t *testing.T, exe string) {
	scratch := newScratch(t)
	keys, migrations := filepath.Join(scratch, "keys"), filepath.Join(scratch, "data", "migrations")
	writeFile(t, filepath.Join(migrations, "credentials.pending"), "pending\n")
	for _, account := range legacyAccounts {
		writeFile(t, filepath.Join(keys, "legacy", account), "old-"+account)
	}
	readOnly := filepath.Join(keys, "current.readonly")
	writeFile(t, readOnly, "")
	migrate(t, exe, scratch, "credentials", true)
	if exists(t, filepath.Join(migrations, "credentials.done")) || !exists(t, filepath.Join(migrations, "credentials.pending")) {
		t.Fatal("a failed write did not leave the migration to be retried")
	}
	if err := os.Remove(readOnly); err != nil {
		t.Fatal(err)
	}
	if reply, _ := migrate(t, exe, scratch, "credentials", false); reply["migrated"] != true {
		t.Fatalf("retry: %v", reply)
	}
	for _, account := range legacyAccounts {
		if readFile(t, filepath.Join(keys, "current", account)) != "old-"+account {
			t.Fatalf("%s was not carried over", account)
		}
	}
	if !exists(t, filepath.Join(migrations, "credentials.done")) {
		t.Fatal("the migration was not recorded")
	}
	signedOut := []string{"stremio-account", "tmdb-api-key"}
	for _, account := range signedOut {
		if err := os.Remove(filepath.Join(keys, "current", account)); err != nil {
			t.Fatal(err)
		}
	}
	// A locked legacy store makes any read of it fail the step.
	writeFile(t, filepath.Join(keys, "legacy.locked"), "")
	if reply, _ := migrate(t, exe, scratch, "credentials", false); reply["migrated"] != false {
		t.Fatalf("reopen: %v", reply)
	}
	for _, account := range signedOut {
		if exists(t, filepath.Join(keys, "current", account)) {
			t.Fatalf("%s came back after sign-out", account)
		}
	}
}

func anAlreadyMigratedProfileNeverReadsLegacyKeys(t *testing.T, exe string) {
	scratch := newScratch(t)
	keys := filepath.Join(scratch, "keys")
	writeFile(t, filepath.Join(scratch, "data", "settings.json"), `{"version":1}`)
	writeFile(t, filepath.Join(keys, "legacy", "stremio-account"), "old-stremio-token")
	writeFile(t, filepath.Join(keys, "legacy.locked"), "")
	if reply, _ := migrate(t, exe, scratch, "credentials", false); reply["migrated"] != false {
		t.Fatalf("pre-marker profile: %v", reply)
	}
	if exists(t, filepath.Join(keys, "current", "stremio-account")) ||
		!exists(t, filepath.Join(scratch, "data", "migrations", "credentials.done")) {
		t.Fatal("the sign-out was undone or not recorded as done")
	}
}

func credentialsStayPendingWhileTheStoreFails(t *testing.T, exe string) {
	scratch := newScratch(t)
	keys := filepath.Join(scratch, "keys")
	if reply, _ := migrate(t, exe, scratch, "credentials", false); reply["credentialsPending"] != false {
		t.Fatalf("nothing armed: %v", reply)
	}
	writeFile(t, filepath.Join(scratch, "data", "migrations", "credentials.pending"), "pending\n")
	writeFile(t, filepath.Join(keys, "legacy", "device-id"), "legacy-dev-123")
	locked := filepath.Join(keys, "legacy.locked")
	writeFile(t, locked, "")
	if reply, _ := migrate(t, exe, scratch, "credentials", true); reply["credentialsPending"] != true {
		t.Fatalf("locked store: %v", reply)
	}
	if err := os.Remove(locked); err != nil {
		t.Fatal(err)
	}
	reply, _ := migrate(t, exe, scratch, "credentials", false)
	if reply["migrated"] != true || reply["credentialsPending"] != false {
		t.Fatalf("unlocked store: %v", reply)
	}
	written, err := os.ReadDir(filepath.Join(keys, "current"))
	if err != nil || len(written) != 1 || readFile(t, filepath.Join(keys, "current", "device-id")) != "legacy-dev-123" {
		t.Fatalf("written keys: %v %v", written, err)
	}
}

func cookiePath(webkit, store string) string {
	return filepath.Join(webkit, "WebsiteDataStore", store, "Cookies", "Cookies.binarycookies")
}

const (
	keptStore    = "2f117324-8c85-8040-6b5e-47151dc0bb7b"
	clearedStore = "bc15882f-c11f-0eab-1b92-9e107a9ebe34"
)

func webkitStoresMigrateOnceAndClearedStaysEmpty(t *testing.T, exe string) {
	scratch := newScratch(t)
	legacy, current := filepath.Join(scratch, "webkit-legacy"), filepath.Join(scratch, "webkit-current")
	migrations := filepath.Join(scratch, "data", "migrations")
	writeFile(t, filepath.Join(migrations, "webkit.pending"), "pending\n")
	writeFile(t, cookiePath(legacy, clearedStore), "signed-in-cookie")
	writeFile(t, filepath.Join(legacy, "WebsiteData", "state"), "default-store")
	if err := os.MkdirAll(current, 0o700); err != nil {
		t.Fatal(err)
	}
	if reply, _ := migrate(t, exe, scratch, "webkit", false); reply["migrated"] != true {
		t.Fatalf("first run: %v", reply)
	}
	if readFile(t, cookiePath(current, clearedStore)) != "signed-in-cookie" ||
		readFile(t, filepath.Join(current, "WebsiteData", "state")) != "default-store" {
		t.Fatal("the stores were not carried over")
	}
	if !exists(t, filepath.Join(migrations, "webkit.done")) || !exists(t, cookiePath(legacy, clearedStore)) {
		t.Fatal("not recorded as done, or the legacy store was removed")
	}
	store := filepath.Join(current, "WebsiteDataStore", clearedStore)
	if err := os.RemoveAll(store); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(store, 0o700); err != nil {
		t.Fatal(err)
	}
	if reply, _ := migrate(t, exe, scratch, "webkit", false); reply["migrated"] != false {
		t.Fatalf("reopen: %v", reply)
	}
	if left, err := os.ReadDir(store); err != nil || len(left) != 0 {
		t.Fatalf("a cleared store came back: %v %v", left, err)
	}
}

func anAlreadyMigratedProfileNeverRestoresAClearedStore(t *testing.T, exe string) {
	scratch := newScratch(t)
	legacy, current := filepath.Join(scratch, "webkit-legacy"), filepath.Join(scratch, "webkit-current")
	writeFile(t, filepath.Join(scratch, "data", "settings.json"), `{"version":1}`)
	writeFile(t, cookiePath(legacy, keptStore), "legacy-cookie")
	writeFile(t, cookiePath(legacy, clearedStore), "legacy-cookie")
	writeFile(t, cookiePath(current, keptStore), "current-stream-cookie")
	if reply, _ := migrate(t, exe, scratch, "webkit", false); reply["migrated"] != false {
		t.Fatalf("pre-marker profile: %v", reply)
	}
	if !exists(t, filepath.Join(scratch, "data", "migrations", "webkit.done")) ||
		exists(t, filepath.Join(current, "WebsiteDataStore", clearedStore)) ||
		readFile(t, cookiePath(current, keptStore)) != "current-stream-cookie" {
		t.Fatal("a cleared store was restored, a current one changed, or the run was not recorded")
	}
}
