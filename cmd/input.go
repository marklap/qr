package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	errNoInput       = errors.New("no input: provide text, --file, or pipe data on stdin")
	errMultipleInput = errors.New("provide exactly one of: text argument or --file")
	errEmptyInput    = errors.New("input is empty")
)

// resolveInput picks the QR payload from exactly one source. Stdin is only
// read as a last resort so an idle open pipe never blocks an explicit input.
func resolveInput(textArgs []string, filePath string, stdin io.Reader, stdinIsTerminal bool) (string, error) {
	hasText := len(textArgs) > 0
	hasFile := filePath != ""

	switch {
	case hasText && hasFile:
		return "", errMultipleInput
	case hasText:
		return requireNonEmpty(textArgs[0])
	case hasFile:
		return readAll(os.ReadFile, filePath)
	case stdinIsTerminal:
		return "", errNoInput
	default:
		return readStdin(stdin)
	}
}

func readAll(read func(string) ([]byte, error), path string) (string, error) {
	data, err := read(path)
	if err != nil {
		return "", fmt.Errorf("reading file: %w", err)
	}
	return requireNonEmpty(string(data))
}

func readStdin(stdin io.Reader) (string, error) {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return "", fmt.Errorf("reading stdin: %w", err)
	}
	return requireNonEmpty(string(data))
}

// requireNonEmpty trims one trailing newline, which `echo` and editors add
// but nobody wants encoded in the QR code.
func requireNonEmpty(raw string) (string, error) {
	trimmed := strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
	if trimmed == "" {
		return "", errEmptyInput
	}
	return trimmed, nil
}
