package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWritableDirsResolvesRelativeLogPath(t *testing.T) {
	wd, _ := os.Getwd()

	t.Setenv("SERVER_LOGPATH", "./logs")
	got := writableDirs()
	if len(got) != 2 || got[0] != wd || got[1] != filepath.Join(wd, "logs") {
		t.Fatalf("relative: got %v", got)
	}

	t.Setenv("SERVER_LOGPATH", "/logs/")
	got = writableDirs()
	if len(got) != 2 || got[1] != "/logs" {
		t.Fatalf("absolute: got %v", got)
	}

	t.Setenv("SERVER_LOGPATH", "")
	if got = writableDirs(); len(got) != 1 {
		t.Fatalf("unset: got %v", got)
	}
}

func TestEnsureOwnedIsNoopForCurrentOwner(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	// chowning to our own uid/gid needs no privileges, so this exercises the
	// create + walk path without root.
	if err := ensureOwned(dir, os.Getuid(), os.Getgid()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ensureOwned(filepath.Dir(dir), os.Getuid(), os.Getgid()); err != nil {
		t.Fatal(err)
	}
}

func TestResolveLinkFollowsSymlinkToMissingTarget(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "real-logs") // does not exist yet
	link := filepath.Join(base, "logs")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if got := resolveLink(link); got != target {
		t.Fatalf("resolveLink = %q, want %q", got, target)
	}
	if got := resolveLink(base); got != base {
		t.Fatalf("plain dir changed: %q", got)
	}
}
