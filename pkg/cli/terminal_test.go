package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestAskInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		silent  bool
		want    []string
		wantErr bool
	}{
		{name: "lines", input: "a\nb\n", want: []string{"a", "b"}},
		// not a terminal, so the input is read as a line
		{name: "silent", input: "pass\n", silent: true, want: []string{"pass"}},
		{name: "no newline at the end", input: "a\nb", want: []string{"a", "b"}},
		{name: "CRLF", input: "y\r\n", want: []string{"y"}},
		{name: "empty line", input: "\n", want: []string{""}},
		{name: "no input", input: "", wantErr: true},
		{name: "no more input", input: "a\n", want: []string{"a"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := strings.NewReader(tt.input)
			out := bytes.Buffer{}
			for i, want := range tt.want {
				got, err := AskInput(in, &out, "prompt: ", tt.silent)
				if err != nil {
					t.Fatalf("AskInput() #%d error = %v", i, err)
				}
				if got != want {
					t.Errorf("AskInput() #%d = %q, want %q", i, got, want)
				}
			}
			if tt.wantErr {
				if _, err := AskInput(in, &out, "prompt: ", false); !errors.Is(err, io.EOF) {
					t.Errorf("AskInput() at the end of the input: error = %v, want EOF", err)
				}
			}
			if !strings.HasPrefix(out.String(), "prompt: ") {
				t.Errorf("output = %q, want the prompt", out.String())
			}
		})
	}
}
