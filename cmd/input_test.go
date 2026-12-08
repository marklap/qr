package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempFile(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolveInput(t *testing.T) {
	tests := []struct {
		name          string
		textArgs      []string
		filePath      string
		stdin         string
		stdinIsTTY    bool
		want          string
		wantErrSubstr string
	}{
		{name: "text argument", textArgs: []string{"hello"}, stdinIsTTY: true, want: "hello"},
		{name: "file", filePath: writeTempFile(t, "from file"), stdinIsTTY: true, want: "from file"},
		{name: "stdin", stdin: "from stdin", stdinIsTTY: false, want: "from stdin"},
		{name: "stdin trailing newline trimmed", stdin: "piped\n", want: "piped"},
		{name: "stdin trailing CRLF trimmed", stdin: "piped\r\n", want: "piped"},
		{name: "file trailing newline trimmed", filePath: writeTempFile(t, "x\n"), stdinIsTTY: true, want: "x"},
		{name: "interior newlines preserved", stdin: "a\nb\n", want: "a\nb"},
		{name: "text arg wins over idle tty", textArgs: []string{"t"}, stdinIsTTY: true, want: "t"},
		{name: "no input on tty", stdinIsTTY: true, wantErrSubstr: "no input"},
		{name: "empty stdin", stdin: "", wantErrSubstr: "empty"},
		{name: "only newline stdin", stdin: "\n", wantErrSubstr: "empty"},
		{name: "text and file", textArgs: []string{"t"}, filePath: "f", stdinIsTTY: true, wantErrSubstr: "exactly one"},
		{name: "text arg ignores piped stdin", textArgs: []string{"t"}, stdin: "piped", stdinIsTTY: false, want: "t"},
		{name: "file ignores piped stdin", filePath: writeTempFile(t, "f"), stdin: "piped", stdinIsTTY: false, want: "f"},
		{name: "missing file", filePath: filepath.Join(t.TempDir(), "nope"), stdinIsTTY: true, wantErrSubstr: "reading file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveInput(tc.textArgs, tc.filePath, strings.NewReader(tc.stdin), tc.stdinIsTTY)
			if tc.wantErrSubstr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErrSubstr) {
					t.Fatalf("want error containing %q, got %v", tc.wantErrSubstr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
