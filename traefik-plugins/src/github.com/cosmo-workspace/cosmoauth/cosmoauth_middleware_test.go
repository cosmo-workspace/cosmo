package cosmoauth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/cosmo-workspace/cosmo/pkg/auth/session"
	"github.com/cosmo-workspace/cosmoauth"
	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/gorilla/sessions"
)

func TestCreateConfig(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "✅ OK",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cosmoauth.CreateConfig()
			snaps.MatchSnapshot(t, got)
		})
	}
}

func TestNew(t *testing.T) {

	tests := []struct {
		name   string
		config *cosmoauth.Config
	}{
		{
			name: "✅ OK",
			config: &cosmoauth.Config{
				LogLevel:          "DEBUG",
				CookieSessionName: "sessionName",
				CookieDomain:      "domain.com",
				CookieHashKey:     "1234567890",
				CookieBlockKey:    "abcdefghij",
				SignInUrl:         "https://xxxx.domain.com",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cosmoauth.New(
				context.Background(),
				http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {}),
				tt.config,
				"auth",
			)
			snaps.MatchSnapshot(t, got)
			snaps.MatchSnapshot(t, err)
		})
	}
}

func TestCosmoAuth_ServeHTTP(t *testing.T) {

	tests := []struct {
		name             string
		url              string
		hasSession       bool
		hasInvaidSession bool
		header           *map[string]string
	}{
		{
			name: "✅ manifest.json",
			url:  "http://localhost/manifest.json",
		},
		{
			name: "❌ cookie empty",
			url:  "http://localhost",
		},
		{
			name:             "❌ invalid cookie",
			url:              "http://localhost",
			hasInvaidSession: true,
		},
		{
			name:       "✅ valid session",
			url:        "http://localhost",
			hasSession: true,
		},
		{
			name:       "✅ valid user",
			url:        "http://localhost",
			hasSession: true,
			header: &map[string]string{
				"X-Cosmo-UserName": "user1",
			},
		},
		{
			name:       "❌ invalid user",
			url:        "http://localhost",
			hasSession: true,
			header: &map[string]string{
				"X-Cosmo-UserName": "userxxx",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})
			cfg := &cosmoauth.Config{
				LogLevel:          "DEBUG",
				CookieSessionName: "sessionName",
				CookieDomain:      "domain.com",
				CookieHashKey:     "12345678901234567890123456789012",
				CookieBlockKey:    "abcdefghijklmnopqrstuABCDEFGHIJK",
				SignInUrl:         "https://xxxx.domain.com",
			}
			handler, err := cosmoauth.New(context.Background(), next, cfg, "cosmo-auth-middleware")
			if err != nil {
				snaps.MatchSnapshot(t, err)
				return
			}
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, tt.url, nil)
			res := httptest.NewRecorder()
			if tt.hasSession {
				store := sessions.NewCookieStore([]byte(cfg.CookieHashKey), []byte(cfg.CookieBlockKey))
				sesInfo := session.Info{
					UserName: "user1",
					Deadline: time.Date(2999, 4, 1, 0, 0, 0, 0, time.Local).Unix(),
				}
				tempRes := httptest.NewRecorder()
				ses, _ := store.New(req, cfg.CookieSessionName)
				ses = session.Set(ses, sesInfo)
				ses.Save(req, tempRes)
				req.Header.Set("Cookie", tempRes.Header().Get("Set-Cookie"))
			} else if tt.hasInvaidSession {
				req.Header.Set("Cookie", cfg.CookieSessionName+"=xxxxxxxxxx")
			}
			if tt.header != nil {
				for key, value := range *tt.header {
					req.Header.Add(key, value)
				}
			}
			// test target
			handler.ServeHTTP(res, req)

			snaps.MatchSnapshot(t, res)
			snaps.MatchSnapshot(t, res.Body.String())
		})
	}
}

func TestCosmoAuth_StripUserNameHeaders(t *testing.T) {
	var got http.Header
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		got = req.Header.Clone()
	})
	// the chart gives the settings of cosmo-auth too, which are not used to authenticate in this mode
	handler, err := cosmoauth.New(context.Background(), next, &cosmoauth.Config{
		StripUserNameHeaders: true,
		CookieSessionName:    "sessionName",
		CookieDomain:         "domain.com",
		CookieHashKey:        "12345678901234567890123456789012",
		CookieBlockKey:       "abcdefghijklmnopqrstuABCDEFGHIJK",
		SignInUrl:            "https://xxxx.domain.com",
	}, "cosmo-auth-strip-headers")
	if err != nil {
		t.Fatal(err)
	}

	// no session cookie
	req := httptest.NewRequest(http.MethodGet, "http://localhost", nil)
	req.Header.Set("X-Cosmo-UserName", "user1")
	req.Header.Set("X-Cosmo-UserName-user1", "1")
	req.Header.Set("x-cosmo-username-USER2", "1")
	req.Header["X_Cosmo_UserName_user3"] = []string{"1"}
	req.Header.Set("X-Cosmo-Other", "keep")
	req.Header.Set("Cookie", "xxx=yyy")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("status = %d, want %d (no authentication in this mode)", res.Code, http.StatusOK)
	}
	if got == nil {
		t.Fatal("the request did not reach the next handler")
	}
	for key := range got {
		if strings.HasPrefix(strings.ReplaceAll(strings.ToLower(key), "_", "-"), "x-cosmo-username") {
			t.Errorf("header %s is not removed", key)
		}
	}
	if got.Get("X-Cosmo-Other") != "keep" || got.Get("Cookie") != "xxx=yyy" {
		t.Errorf("other headers must be kept: %v", got)
	}
}

// TestCosmoAuth_WorkspaceRoute builds the middleware chain of a private workspace route
// that the controller generates (pkg/workspace/traefik_ingressroute.go):
// strip headers -> user name headers of each allowed user -> user name headers of the owner -> auth -> workspace
func TestCosmoAuth_WorkspaceRoute(t *testing.T) {
	cfg := &cosmoauth.Config{
		LogLevel:          "DEBUG",
		CookieSessionName: "sessionName",
		CookieDomain:      "domain.com",
		CookieHashKey:     "12345678901234567890123456789012",
		CookieBlockKey:    "abcdefghijklmnopqrstuABCDEFGHIJK",
		SignInUrl:         "https://xxxx.domain.com",
	}
	// the request part of the Traefik headers middleware of cosmo-username-headers
	userNameHeaders := func(user string, next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			req.Header.Set("X-Cosmo-UserName", user)
			req.Header.Set("X-Cosmo-UserName-"+user, "1")
			next.ServeHTTP(rw, req)
		})
	}
	sessionCookie := func(user string) string {
		store := sessions.NewCookieStore([]byte(cfg.CookieHashKey), []byte(cfg.CookieBlockKey))
		req := httptest.NewRequest(http.MethodGet, "http://localhost", nil)
		ses, _ := store.New(req, cfg.CookieSessionName)
		ses = session.Set(ses, session.Info{
			UserName: user,
			Deadline: time.Date(2999, 4, 1, 0, 0, 0, 0, time.Local).Unix(),
		})
		res := httptest.NewRecorder()
		if err := ses.Save(req, res); err != nil {
			t.Fatal(err)
		}
		return res.Header().Get("Set-Cookie")
	}

	tests := []struct {
		name string
		user string
		// method of the request, GET if empty
		method string
		// path of the request, "/" if empty
		path   string
		header map[string]string
		// the workspace is not shared with the user "shared"
		notShared bool
		// the user name header middleware of the owner does not set the header X-Cosmo-UserName
		noOwnerHeader bool
		wantStatus    int
		// the headers X-Cosmo-UserName and X-Cosmo-UserName-* passed to the workspace
		wantUserNameHeaders []string
	}{
		{name: "✅ owner", user: "owner", wantStatus: http.StatusOK,
			wantUserNameHeaders: []string{"X-Cosmo-Username", "X-Cosmo-Username-Owner", "X-Cosmo-Username-Shared"}},
		{name: "✅ allowed user", user: "shared", wantStatus: http.StatusOK,
			wantUserNameHeaders: []string{"X-Cosmo-Username", "X-Cosmo-Username-Owner", "X-Cosmo-Username-Shared"}},
		{name: "❌ other user", user: "other", wantStatus: http.StatusForbidden},
		{
			name:       "❌ other user with the header of the user",
			user:       "other",
			header:     map[string]string{"X-Cosmo-UserName-other": "1"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "❌ other user with the header of the user in other case",
			user:       "other",
			header:     map[string]string{"x-cosmo-username-OTHER": "anything"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "❌ other user with the header of the owner name",
			user:       "other",
			header:     map[string]string{"X-Cosmo-UserName": "other"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:          "❌ owner when the header X-Cosmo-UserName is not set",
			user:          "owner",
			notShared:     true,
			noOwnerHeader: true,
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "❌ other user when the header X-Cosmo-UserName is not set",
			user:          "other",
			notShared:     true,
			noOwnerHeader: true,
			wantStatus:    http.StatusForbidden,
		},
		{
			name:       "✅ /manifest.json without session and without the user name headers",
			path:       "/manifest.json",
			wantStatus: http.StatusOK,
		},
		{
			name:       "✅ HEAD /manifest.json without session",
			method:     http.MethodHead,
			path:       "/manifest.json",
			wantStatus: http.StatusOK,
		},
		{
			name:       "❌ POST /manifest.json without session",
			method:     http.MethodPost,
			path:       "/manifest.json",
			wantStatus: http.StatusFound,
		},
		{
			name:       "❌ other paths which end with /manifest.json without session",
			path:       "/dir/manifest.json",
			wantStatus: http.StatusFound,
		},
		{
			name:       "❌ /manifest.json in other case without session",
			path:       "/Manifest.json",
			wantStatus: http.StatusFound,
		},
		{
			name:       "❌ other user to other paths which end with /manifest.json",
			user:       "other",
			path:       "/dir/manifest.json",
			wantStatus: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reached := false
			var got http.Header
			workspace := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				reached = true
				got = req.Header.Clone()
			})
			auth, err := cosmoauth.New(context.Background(), workspace, cfg, "cosmo-auth")
			if err != nil {
				t.Fatal(err)
			}
			owner := userNameHeaders("owner", auth)
			if tt.noOwnerHeader {
				owner = auth
			}
			chain := userNameHeaders("shared", owner)
			if tt.notShared {
				chain = owner
			}
			strip, err := cosmoauth.New(context.Background(), chain,
				&cosmoauth.Config{StripUserNameHeaders: true}, "cosmo-auth-strip-headers")
			if err != nil {
				t.Fatal(err)
			}

			path := tt.path
			if path == "" {
				path = "/"
			}
			method := tt.method
			if method == "" {
				method = http.MethodGet
			}
			req := httptest.NewRequest(method, "http://localhost"+path, nil)
			if tt.user != "" {
				req.Header.Set("Cookie", sessionCookie(tt.user))
			}
			for key, value := range tt.header {
				req.Header.Set(key, value)
			}
			res := httptest.NewRecorder()
			strip.ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.Code, tt.wantStatus)
			}
			if reached != (tt.wantStatus == http.StatusOK) {
				t.Errorf("reached the workspace = %v, want %v", reached, tt.wantStatus == http.StatusOK)
			}
			if reached {
				// only the user name headers set by the middlewares, and no other headers of cosmo-auth
				gotUserNameHeaders := []string{}
				for key := range got {
					if strings.HasPrefix(strings.ToLower(key), "x-cosmo-") {
						gotUserNameHeaders = append(gotUserNameHeaders, key)
					}
				}
				sort.Strings(gotUserNameHeaders)
				want := tt.wantUserNameHeaders
				if want == nil {
					want = []string{}
				}
				if !reflect.DeepEqual(gotUserNameHeaders, want) {
					t.Errorf("headers passed to the workspace = %v, want %v", gotUserNameHeaders, want)
				}
			}
		})
	}
}

// TestCosmoAuth_DashboardRoute uses the authentication middleware without the other middlewares,
// as the route of the dashboard (charts/cosmo/templates/dashboard/ingressroute.yaml).
func TestCosmoAuth_DashboardRoute(t *testing.T) {
	cfg := &cosmoauth.Config{
		CookieSessionName: "sessionName",
		CookieDomain:      "domain.com",
		CookieHashKey:     "12345678901234567890123456789012",
		CookieBlockKey:    "abcdefghijklmnopqrstuABCDEFGHIJK",
		SignInUrl:         "https://xxxx.domain.com",
	}
	store := sessions.NewCookieStore([]byte(cfg.CookieHashKey), []byte(cfg.CookieBlockKey))
	tmp := httptest.NewRequest(http.MethodGet, "http://localhost", nil)
	ses, _ := store.New(tmp, cfg.CookieSessionName)
	ses = session.Set(ses, session.Info{UserName: "user1"})
	saved := httptest.NewRecorder()
	if err := ses.Save(tmp, saved); err != nil {
		t.Fatal(err)
	}

	reached := false
	auth, err := cosmoauth.New(context.Background(), http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		reached = true
	}), cfg, "cosmo-auth")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "http://localhost/dashboard.v1alpha1.UserService/GetUser", nil)
	req.Header.Set("Cookie", saved.Header().Get("Set-Cookie"))
	res := httptest.NewRecorder()
	auth.ServeHTTP(res, req)

	if res.Code != http.StatusOK || !reached {
		t.Errorf("status = %d, reached = %v, want %d and reached (no user name header is required)", res.Code, reached, http.StatusOK)
	}
}
