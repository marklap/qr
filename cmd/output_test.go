package cmd

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderPNGProducesDecodablePNG(t *testing.T) {
	data, err := renderPNG("hello")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("output is not a valid PNG: %v", err)
	}
}

func TestWriteFileCreatesParentDirectories(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "a", "b", "out.png")
	if err := writeFile(dest, []byte("data"), false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != "data" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestWriteFileRefusesOverwriteWithoutForce(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out.png")
	if err := os.WriteFile(dest, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := writeFile(dest, []byte("new"), false)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("want error mentioning --force, got %v", err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != "original" {
		t.Fatalf("existing file was modified: %q", got)
	}
}

func TestWriteFileOverwritesWithForce(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out.png")
	if err := os.WriteFile(dest, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(dest, []byte("new"), true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != "new" {
		t.Fatalf("got %q", got)
	}
}
