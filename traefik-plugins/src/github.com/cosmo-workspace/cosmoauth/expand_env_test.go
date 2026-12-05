package cosmoauth

import (
	"context"
	"net/http"
	"testing"
)

func TestExpandEnv(t *testing.T) {
	t.Setenv("COOKIE_HASHKEY", "hash$key")
	t.Setenv("abc", "ABC")

	tests := []struct {
		value string
		want  string
	}{
		{value: "${COOKIE_HASHKEY}", want: "hash$key"},
		{value: "${abc}", want: "ABC"},
		{value: "${UNSET_VARIABLE}", want: ""},
		{value: "plain", want: "plain"},
		{value: "", want: ""},
		// "$" in other values is kept
		{value: "ab$abc", want: "ab$abc"},
		{value: "ab${abc}", want: "ab${abc}"},
		{value: "${abc}cd", want: "${abc}cd"},
		{value: "https://${abc}/#/signin", want: "https://${abc}/#/signin"},
		{value: "$abc", want: "$abc"},
		{value: "${}", want: "${}"},
		{value: "${a-b}", want: "${a-b}"},
		{value: "${abc}${abc}", want: "${abc}${abc}"},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			if got := expandEnv(tt.value); got != tt.want {
				t.Errorf("expandEnv(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestNew_ExpandEnv(t *testing.T) {
	t.Setenv("COOKIE_BLOCKKEY", "block$key")
	t.Setenv("LOG_LEVEL", "DEBUG")

	h, err := New(context.Background(), http.NotFoundHandler(), &Config{
		LogLevel:          "${LOG_LEVEL}",
		CookieSessionName: "session",
		CookieHashKey:     "hash$key",
		CookieBlockKey:    "${COOKIE_BLOCKKEY}",
		SignInUrl:         "https://example.com/$path",
	}, "auth")
	if err != nil {
		t.Fatal(err)
	}
	p := h.(*CosmoAuth)

	if p.config.CookieHashKey != "hash$key" {
		t.Errorf("CookieHashKey = %q, want %q", p.config.CookieHashKey, "hash$key")
	}
	if p.config.CookieBlockKey != "block$key" {
		t.Errorf("CookieBlockKey = %q, want %q", p.config.CookieBlockKey, "block$key")
	}
	if p.config.SignInUrl != "https://example.com/$path" {
		t.Errorf("SignInUrl = %q, want %q", p.config.SignInUrl, "https://example.com/$path")
	}
	if p.config.LogLevel != "DEBUG" || p.log.level != logLevelDebug {
		t.Errorf("LogLevel = %q, logger level = %d, want DEBUG", p.config.LogLevel, p.log.level)
	}
}
