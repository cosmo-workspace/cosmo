package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"golang.org/x/term"
)

// IsTerminal returns whether in is a terminal, e.g. the stdin of a command run without a pipe.
func IsTerminal(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && isatty.IsTerminal(f.Fd())
}

func ReadFromPipedStdin(in io.Reader) (string, error) {
	if IsTerminal(in) {
		return "", fmt.Errorf("not terminal")
	}
	input, err := io.ReadAll(in)
	if err != nil {
		return "", fmt.Errorf("failed to read input from stdin: %w", err)
	}
	return replaceLast(string(input), "\n", ""), nil
}

func replaceLast(s, old, new string) string {
	i := strings.LastIndex(s, old)
	if i == -1 {
		return s
	}
	return s[:i] + new + s[i+len(old):]
}

// AskInput writes the prompt to out and reads a line from in.
// With silent, the input is not echoed if in is a terminal.
func AskInput(in io.Reader, out io.Writer, prompt string, silent bool) (string, error) {
	fmt.Fprint(out, prompt)

	var input []byte
	var err error
	if silent && IsTerminal(in) {
		input, err = term.ReadPassword(int(in.(*os.File).Fd()))
		fmt.Fprintln(out)
	} else {
		input, err = readLine(in)
	}
	if err != nil {
		return "", fmt.Errorf("failed to read input : %w", err)
	}
	return strings.TrimRight(string(input), "\r"), nil
}

// readLine reads up to a newline (not included) one byte at a time, so that the next call reads the next line
// (a buffered reader would take the following lines with it)
func readLine(in io.Reader) ([]byte, error) {
	var line []byte
	b := make([]byte, 1)
	for {
		n, err := in.Read(b)
		if n > 0 {
			if b[0] == '\n' {
				return line, nil
			}
			line = append(line, b[0])
		}
		if errors.Is(err, io.EOF) && len(line) > 0 {
			return line, nil
		}
		if err != nil {
			return nil, err
		}
	}
}
