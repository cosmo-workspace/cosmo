package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

func TestMetricsServerOptions(t *testing.T) {
	testEnv := &envtest.Environment{}
	cfg, err := testEnv.Start()
	if err != nil {
		t.Fatalf("failed to start envtest: %v", err)
	}
	t.Cleanup(func() {
		if err := testEnv.Stop(); err != nil {
			t.Errorf("failed to stop envtest: %v", err)
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	c, err := client.New(cfg, client.Options{})
	if err != nil {
		t.Fatalf("failed to create a client: %v", err)
	}
	readerToken := createServiceAccountToken(ctx, t, c, "metrics-reader", true)
	otherToken := createServiceAccountToken(ctx, t, c, "no-permission", false)

	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		// the metrics server uses a self-signed certificate
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	t.Run("secure", func(t *testing.T) {
		url := startMetricsServer(ctx, t, cfg, metricsServerOptions("127.0.0.1:0", true), "https")

		tests := []struct {
			name       string
			token      string
			wantStatus int
		}{
			{name: "no token", token: "", wantStatus: http.StatusUnauthorized},
			// controller-runtime answers 500 when the TokenReview of a token fails with an error, as for a malformed token
			{name: "invalid token", token: "invalid", wantStatus: http.StatusInternalServerError},
			{name: "token without the permission", token: otherToken, wantStatus: http.StatusForbidden},
			{name: "token with the permission", token: readerToken, wantStatus: http.StatusOK},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				status, body := getMetrics(t, httpClient, url, tt.token)
				if status != tt.wantStatus {
					t.Errorf("status = %d, want %d", status, tt.wantStatus)
				}
				if tt.wantStatus == http.StatusOK && !strings.Contains(body, "# HELP ") {
					t.Errorf("body does not contain metrics: %q", body)
				}
			})
		}

		t.Run("plain http", func(t *testing.T) {
			resp, err := httpClient.Get(strings.Replace(url, "https://", "http://", 1))
			if err != nil {
				t.Fatalf("failed to get: %v", err)
			}
			resp.Body.Close()
			// net/http answers 400 to an HTTP request to an HTTPS server
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
			}
		})
	})

	t.Run("insecure", func(t *testing.T) {
		url := startMetricsServer(ctx, t, cfg, metricsServerOptions("127.0.0.1:0", false), "http")

		status, body := getMetrics(t, httpClient, url, "")
		if status != http.StatusOK {
			t.Errorf("status = %d, want %d", status, http.StatusOK)
		}
		if !strings.Contains(body, "# HELP ") {
			t.Errorf("body does not contain metrics: %q", body)
		}
	})
}

// startMetricsServer starts a metrics server and returns the URL of its metrics.
func startMetricsServer(ctx context.Context, t *testing.T, cfg *rest.Config, opts server.Options, scheme string) string {
	t.Helper()
	httpClient, err := rest.HTTPClientFor(cfg)
	if err != nil {
		t.Fatalf("failed to create an HTTP client: %v", err)
	}
	srv, err := server.NewServer(opts, cfg, httpClient)
	if err != nil {
		t.Fatalf("failed to create the metrics server: %v", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := srv.Start(ctx); err != nil {
			t.Errorf("the metrics server stopped: %v", err)
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	bindAddr, ok := srv.(interface{ GetBindAddr() string })
	if !ok {
		t.Fatalf("the metrics server does not tell its address")
	}
	deadline := time.Now().Add(10 * time.Second)
	for bindAddr.GetBindAddr() == "" {
		if time.Now().After(deadline) {
			t.Fatalf("the metrics server did not start")
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Sprintf("%s://%s/metrics", scheme, bindAddr.GetBindAddr())
}

func getMetrics(t *testing.T, httpClient *http.Client, url, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("failed to create a request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("failed to get: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read the body: %v", err)
	}
	return resp.StatusCode, string(body)
}

// createServiceAccountToken creates a ServiceAccount and returns its token.
// When canGetMetrics is true, the ServiceAccount may get /metrics as with the ClusterRole cosmo-metrics-reader of the chart.
func createServiceAccountToken(ctx context.Context, t *testing.T, c client.Client, name string, canGetMetrics bool) string {
	t.Helper()
	sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: metav1.NamespaceDefault}}
	if err := c.Create(ctx, sa); err != nil {
		t.Fatalf("failed to create the ServiceAccount: %v", err)
	}

	if canGetMetrics {
		role := &rbacv1.ClusterRole{
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Rules:      []rbacv1.PolicyRule{{NonResourceURLs: []string{"/metrics"}, Verbs: []string{"get"}}},
		}
		if err := c.Create(ctx, role); err != nil {
			t.Fatalf("failed to create the ClusterRole: %v", err)
		}
		binding := &rbacv1.ClusterRoleBinding{
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Subjects:   []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Name: name, Namespace: metav1.NamespaceDefault}},
			RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: name},
		}
		if err := c.Create(ctx, binding); err != nil {
			t.Fatalf("failed to create the ClusterRoleBinding: %v", err)
		}
	}

	req := &authenticationv1.TokenRequest{}
	if err := c.SubResource("token").Create(ctx, sa, req); err != nil {
		t.Fatalf("failed to create a token: %v", err)
	}
	if req.Status.Token == "" {
		t.Fatalf("the token is empty")
	}
	return req.Status.Token
}
