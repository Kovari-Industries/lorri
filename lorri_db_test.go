package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A watch client must not checkpoint and unlink the daemon's live WAL.
// SQLite's POSIX locks are per-process, so two connections in one test
// process alone won't exercise the broken client/daemon interaction.
func TestWatchClientPreservesDaemonWAL(t *testing.T) {
	const key = "LORRI_TEST_WATCH_DB"
	if path := os.Getenv(key); path != "" {
		client, err := OpenLorriDB(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := client.UpsertProject("/test/shell.nix", false, ""); err != nil {
			t.Fatal(err)
		}
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		return
	}

	path := filepath.Join(t.TempDir(), "lorri.sqlite")
	daemon, err := OpenLorriDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer daemon.Close()
	wal, err := os.Stat(path + "-wal")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestWatchClientPreservesDaemonWAL$")
	cmd.Env = append(os.Environ(), key+"="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("watch client: %v: %s", err, out)
	}
	if after, err := os.Stat(path + "-wal"); err != nil || !os.SameFile(wal, after) {
		t.Fatalf("watch client removed or replaced the daemon's WAL: %v", err)
	}
	projects, err := daemon.ListProjects()
	if err != nil || len(projects) != 1 || projects[0].NixFile != "/test/shell.nix" {
		t.Fatalf("daemon cannot see watch registration: %v, %v", projects, err)
	}
}
