package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// readValue is readSecret for a vault value: piped input is sent as it is, and
// the server decides about the final line break.
func readValue() (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return readSecret("Value: ")
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err == nil && len(b) == 0 {
		err = errors.New("nothing on standard input")
	}
	return string(b), err
}

// readSecret reads without echo from a terminal, or all of a pipe.
func readSecret(prompt string) (string, error) {
	if fd := int(os.Stdin.Fd()); term.IsTerminal(fd) {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err != nil {
		return "", err
	}
	if s := strings.TrimRight(string(b), "\r\n"); s != "" {
		return s, nil
	}
	return "", errors.New("nothing on standard input")
}
