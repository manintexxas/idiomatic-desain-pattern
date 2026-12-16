package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteOutputAtomicDoesNotOverwriteByDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.bin")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeOutputAtomic(path, []byte("new"), false); err == nil {
		t.Fatal("expected existing output to be protected")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Fatalf("existing output was modified: %q", got)
	}
}

func TestWriteOutputAtomicForceReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.bin")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeOutputAtomic(path, []byte("new"), true); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("got %q, want new", got)
	}
}

func TestValidateOutputPathsRejectsHardLinkToSource(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "source.jpg")
	alias := filepath.Join(directory, "alias.jpg")
	metadata := filepath.Join(directory, "report.json")

	if err := os.WriteFile(source, []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(source, alias); err != nil {
		t.Skipf("hard links are unavailable on this filesystem: %v", err)
	}
	if err := validateOutputPaths(source, alias, metadata); err == nil {
		t.Fatal("expected hard-link alias to source to be rejected")
	}
}

func TestValidateOutputPathsRejectsSameImageAndMetadataDestination(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "same-output")
	if err := validateOutputPaths("input.jpg", destination, destination); err == nil {
		t.Fatal("expected identical output paths to be rejected")
	}
}
