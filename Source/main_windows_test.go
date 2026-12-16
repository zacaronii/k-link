package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSavedOffsetsFile(t *testing.T) {
	appData, docs := t.TempDir(), t.TempDir()
	t.Setenv("AppData", appData)
	real := dataDir
	dataDir = func() (string, error) { return filepath.Join(docs, "K-Link"), nil }
	t.Cleanup(func() { dataDir = real })
	if got, err := loadOffsets(); err != nil || got != "{}" {
		t.Fatalf("missing file: %q (%v)", got, err)
	}
	// Offsets saved by 2.0.1 in AppData are still found until the next save.
	legacy := filepath.Join(appData, "K-Link", "saved-offsets.json")
	os.MkdirAll(filepath.Dir(legacy), 0o700)
	os.WriteFile(legacy, []byte(`{"old":{}}`), 0o600)
	if got, err := loadOffsets(); err != nil || got != `{"old":{}}` {
		t.Fatalf("legacy file: %q (%v)", got, err)
	}
	if err := storeOffsets("not json"); err == nil {
		t.Fatal("stored invalid JSON")
	}
	want := `{"711-83136":{"offsets":[-20,-180,1995,30,-60]}}`
	if err := storeOffsets(want); err != nil {
		t.Fatal(err)
	}
	if got, err := loadOffsets(); err != nil || got != want {
		t.Fatalf("round trip: %q (%v)", got, err)
	}
	// Replacing keeps one file and no temporary left behind.
	if err := storeOffsets(`{}`); err != nil {
		t.Fatal(err)
	}
	name, _ := offsetsFile()
	entries, _ := os.ReadDir(filepath.Dir(name))
	if len(entries) != 1 || entries[0].Name() != "saved-offsets.json" {
		t.Fatalf("files: %v", entries)
	}
	if err := os.WriteFile(name, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadOffsets(); err == nil {
		t.Fatal("loaded invalid JSON")
	}
}
