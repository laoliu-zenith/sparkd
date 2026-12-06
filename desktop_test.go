package main

import (
	"os"
	"path/filepath"
	"testing"

	"sparkd/unit"
)

func TestEnsureDesktop(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "gone-desktop")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := desktopCandidates
	desktopCandidates = []string{bin}
	defer func() { desktopCandidates = old }()

	got := ensureDesktop(nil)
	if len(got) != 1 {
		t.Fatalf("got %d services, want 1", len(got))
	}
	if got[0].Name != "gone-desktop" || got[0].Cmd != bin || !got[0].Enable || !got[0].Restart {
		t.Fatalf("unexpected synthetic unit: %+v", got[0])
	}

	// An explicit unit must win over the fallback.
	explicit := []unit.Service{{Name: "gone-desktop", Cmd: "/custom/path", Enable: true}}
	if got := ensureDesktop(explicit); len(got) != 1 || got[0].Cmd != "/custom/path" {
		t.Fatalf("explicit unit not respected: %+v", got)
	}

	// No binary means no service.
	desktopCandidates = []string{filepath.Join(dir, "missing")}
	if got := ensureDesktop(nil); len(got) != 0 {
		t.Fatalf("unexpected service without a binary: %+v", got)
	}
}
