/*
Copyright © 2023 NAME HERE cosmo-workspace
*/
package dashboard

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/go-logr/logr/funcr"
	_ "k8s.io/client-go/plugin/pkg/client/auth/gcp"
)

func TestNewRootCmd(t *testing.T) {

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "❌ flags are required",
			args: []string{
				"--ldap-url=xxxx",
			},
		},
		{
			name: "❌ cookie-hashkey is minimum 16 characters",
			args: []string{
				"--cookie-hashkey=123456789012345",
				"--cookie-blockkey=1234567890123456",
				"--insecure",
			},
		},
		{
			name: "❌ cookie-blockkey is minimum 16 characters",
			args: []string{
				"--cookie-hashkey=1234567890123456",
				"--cookie-blockkey=yyy",
				"--insecure",
			},
		},
		{
			name: "❌ ldap-url is invalid",
			args: []string{
				"--cookie-hashkey=1234567890123456",
				"--cookie-blockkey=1234567890123456",
				"--ldap-url=ldap://sss  ssss",
				"--ldap-basedn=xxxx",
				"--ldap-user-attr=yyyy",
				"--insecure",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outBuf := bytes.NewBufferString("")
			o := &options{}
			rootCmd := NewRootCmd(o)
			rootCmd.SetOutput(outBuf)
			rootCmd.SetArgs(tt.args)
			_ = rootCmd.Execute()
			out, _ := io.ReadAll(outBuf)
			snaps.MatchSnapshot(t, string(out))
		})
	}
}

func Test_options_newLdapAuthorizer_ServerName(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{url: "ldaps://ldap.example.com", want: "ldap.example.com"},
		{url: "ldaps://ldap.example.com:1636", want: "ldap.example.com"},
		{url: "ldap://ldap.example.com:389", want: "ldap.example.com"},
		{url: "ldaps://[::1]:636", want: "::1"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			o := &options{LdapURL: tt.url}
			a, err := o.newLdapAuthorizer()
			if err != nil {
				t.Fatal(err)
			}
			if got := a.TlsConfig.ServerName; got != tt.want {
				t.Errorf("ServerName = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_printOptions_redactsSecrets(t *testing.T) {
	var out strings.Builder
	orig := setupLog
	setupLog = funcr.New(func(prefix, args string) { out.WriteString(args) }, funcr.Options{})
	t.Cleanup(func() { setupLog = orig })

	printOptions(&options{
		CookieHashKey:          "test-hash-key-value",
		CookieBlockKey:         "test-block-key-value",
		LdapSearchBindPassword: "test-ldap-password-value",
		LdapSearchBindDN:       "cn=search",
	})

	got := out.String()
	for _, v := range []string{"test-hash-key-value", "test-block-key-value", "test-ldap-password-value"} {
		if strings.Contains(got, v) {
			t.Errorf("printOptions() logs a secret value: %s", v)
		}
	}
	for _, v := range []string{`"CookieHashKey"="(redacted)"`, `"LdapSearchBindPassword"="(redacted)"`, `"LdapSearchBindDN"="cn=search"`} {
		if !strings.Contains(got, v) {
			t.Errorf("printOptions() = %s, want %s", got, v)
		}
	}
}

func Test_options_Complete_LdapSearchPassword(t *testing.T) {
	tests := []struct {
		name string
		flag string
		env  string
		want string
	}{
		{name: "from the environment variable", env: "from-env", want: "from-env"},
		{name: "the flag wins", flag: "from-flag", env: "from-env", want: "from-flag"},
		{name: "neither", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(envLdapSearchPassword, tt.env)
			o := &options{LdapURL: "ldap://ldap.example.com", LdapSearchBindPassword: tt.flag}
			if err := o.Complete(nil, nil); err != nil {
				t.Fatal(err)
			}
			a, err := o.newLdapAuthorizer()
			if err != nil {
				t.Fatal(err)
			}
			if got := a.SearchBindPassword; got != tt.want {
				t.Errorf("SearchBindPassword = %q, want %q", got, tt.want)
			}
		})
	}
}
