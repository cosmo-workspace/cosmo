package cosmoauth

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"
)

// captureLogs makes the outputs of all levels write to the returned buffers during the test.
func captureLogs(t *testing.T) (debug, info, errors *bytes.Buffer) {
	debug, info, errors = &bytes.Buffer{}, &bytes.Buffer{}, &bytes.Buffer{}
	prevDebug, prevInfo, prevError := debugOutput.Writer(), infoOutput.Writer(), errorOutput.Writer()
	debugOutput.SetOutput(debug)
	infoOutput.SetOutput(info)
	errorOutput.SetOutput(errors)
	t.Cleanup(func() {
		debugOutput.SetOutput(prevDebug)
		infoOutput.SetOutput(prevInfo)
		errorOutput.SetOutput(prevError)
	})
	return debug, info, errors
}

func newMiddleware(t *testing.T, logLevel string) *CosmoAuth {
	h, err := New(context.Background(), http.NotFoundHandler(), &Config{LogLevel: logLevel}, "auth-"+logLevel)
	if err != nil {
		t.Fatal(err)
	}
	return h.(*CosmoAuth)
}

func TestLogger_Levels(t *testing.T) {
	tests := []struct {
		level                       string
		wantDebug, wantInfo, wantEr bool
	}{
		{level: "DEBUG", wantDebug: true, wantInfo: true, wantEr: true},
		{level: "INFO", wantDebug: false, wantInfo: true, wantEr: true},
		{level: "ERROR", wantDebug: false, wantInfo: false, wantEr: true},
		{level: "", wantDebug: false, wantInfo: true, wantEr: true},
		{level: "unknown", wantDebug: false, wantInfo: true, wantEr: true},
	}
	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			debug, info, errors := captureLogs(t)
			l := newLogger(tt.level)
			l.Debugf("debug message")
			l.Infof("info message")
			l.Errorf("error message")
			if got := strings.Contains(debug.String(), "debug message"); got != tt.wantDebug {
				t.Errorf("debug log written = %v, want %v", got, tt.wantDebug)
			}
			if got := strings.Contains(info.String(), "info message"); got != tt.wantInfo {
				t.Errorf("info log written = %v, want %v", got, tt.wantInfo)
			}
			if got := strings.Contains(errors.String(), "error message"); got != tt.wantEr {
				t.Errorf("error log written = %v, want %v", got, tt.wantEr)
			}
		})
	}
}

// The log level of a Middleware does not change by other Middlewares,
// and a Middleware created again with a lower level stops writing the debug logs.
func TestLogger_LevelOfEachMiddleware(t *testing.T) {
	debug, _, _ := captureLogs(t)

	// Traefik creates each Middleware with New
	debugMiddleware := newMiddleware(t, "DEBUG")
	infoMiddleware := newMiddleware(t, "INFO")

	debugMiddleware.log.Debugf("from the DEBUG middleware")
	infoMiddleware.log.Debugf("from the INFO middleware")

	if !strings.Contains(debug.String(), "from the DEBUG middleware") {
		t.Errorf("the DEBUG middleware does not write the debug log: %q", debug.String())
	}
	if strings.Contains(debug.String(), "from the INFO middleware") {
		t.Errorf("the INFO middleware writes the debug log: %q", debug.String())
	}

	// When the level of the DEBUG Middleware is lowered to INFO, Traefik creates it again with New,
	// and the new one is used instead of the old one, without a restart of Traefik.
	debug.Reset()
	lowered := newMiddleware(t, "INFO")
	lowered.log.Debugf("after lowering the level")
	if debug.Len() != 0 {
		t.Errorf("the debug log is written after lowering the level: %q", debug.String())
	}
	// the old Middleware is no longer used, but it still has its own level
	debugMiddleware.log.Debugf("from the old DEBUG middleware")
	if !strings.Contains(debug.String(), "from the old DEBUG middleware") {
		t.Errorf("the level of the old middleware is changed by the new one: %q", debug.String())
	}
}
