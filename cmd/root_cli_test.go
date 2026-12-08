package cmd_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/marklap/qr/cmd"
)

func run(t *testing.T, stdin string, stdinIsTerminal bool, args ...string) error {
	t.Helper()
	command := cmd.NewRootCmd(cmd.Streams{
		In:           strings.NewReader(stdin),
		Out:          &bytes.Buffer{},
		Err:          &bytes.Buffer{},
		InIsTerminal: stdinIsTerminal,
	})
	command.SetArgs(args)
	return command.Execute()
}

func decodeQR(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatalf("not a PNG: %v", err)
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatal(err)
	}
	result, err := qrcode.NewQRCodeReader().Decode(bitmap, nil)
	if err != nil {
		t.Fatalf("could not decode QR: %v", err)
	}
	return result.GetText()
}

func outPath(t *testing.T) string {
	return filepath.Join(t.TempDir(), "out.png")
}

func TestQRCodeRoundTripsFromEachInputSource(t *testing.T) {
	inputFile := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(inputFile, []byte("https://example.com/file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		stdin string
		tty   bool
		args  func(out string) []string
		want  string
	}{
		{"text argument", "", true, func(o string) []string { return []string{"hello world", "-o", o} }, "hello world"},
		{"file", "", true, func(o string) []string { return []string{"-f", inputFile, "-o", o} }, "https://example.com/file"},
		{"stdin", "piped text\n", false, func(o string) []string { return []string{"-o", o} }, "piped text"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := outPath(t)
			if err := run(t, tc.stdin, tc.tty, tc.args(out)...); err != nil {
				t.Fatal(err)
			}
			if got := decodeQR(t, out); got != tc.want {
				t.Fatalf("decoded %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFailuresProduceErrorsAndNoFile(t *testing.T) {
	tests := []struct {
		name string
		tty  bool
		args func(out string) []string
	}{
		{"no input", true, func(o string) []string { return []string{"-o", o} }},
		{"text and file", true, func(o string) []string { return []string{"t", "-f", "x", "-o", o} }},
		{"missing output flag", true, func(string) []string { return []string{"t"} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := outPath(t)
			if err := run(t, "", tc.tty, tc.args(out)...); err == nil {
				t.Fatal("expected an error")
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatalf("output file should not exist, stat err: %v", err)
			}
		})
	}
}

func TestExistingOutputRequiresForce(t *testing.T) {
	out := outPath(t)
	if err := run(t, "", true, "first", "-o", out); err != nil {
		t.Fatal(err)
	}
	if err := run(t, "", true, "second", "-o", out); err == nil {
		t.Fatal("expected overwrite refusal")
	}
	if got := decodeQR(t, out); got != "first" {
		t.Fatalf("file changed without --force: %q", got)
	}
	if err := run(t, "", true, "second", "-o", out, "--force"); err != nil {
		t.Fatal(err)
	}
	if got := decodeQR(t, out); got != "second" {
		t.Fatalf("got %q", got)
	}
}
