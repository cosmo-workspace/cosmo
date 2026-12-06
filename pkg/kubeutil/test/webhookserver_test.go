package test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// writeCert writes a self-signed certificate of 127.0.0.1, tls.crt and tls.key, to dir.
func writeCert(t *testing.T, dir string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tls.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tls.key"), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
}

// webhookURLs returns the URLs of all the webhooks in the cluster.
func webhookURLs(t *testing.T, c client.Client) []string {
	t.Helper()
	var urls []string
	var mutatings admissionregistrationv1.MutatingWebhookConfigurationList
	if err := c.List(context.Background(), &mutatings); err != nil {
		t.Fatal(err)
	}
	for _, conf := range mutatings.Items {
		for _, w := range conf.Webhooks {
			urls = append(urls, ptr.Deref(w.ClientConfig.URL, ""))
		}
	}
	var validatings admissionregistrationv1.ValidatingWebhookConfigurationList
	if err := c.List(context.Background(), &validatings); err != nil {
		t.Fatal(err)
	}
	for _, conf := range validatings.Items {
		for _, w := range conf.Webhooks {
			urls = append(urls, ptr.Deref(w.ClientConfig.URL, ""))
		}
	}
	return urls
}

func TestWebhookServerPortInUse(t *testing.T) {
	// the port of envtest, which another process has taken
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	port := taken.Addr().(*net.TCPAddr).Port

	dir := t.TempDir()
	writeCert(t, dir)
	c := fake.NewClientBuilder().WithObjects(
		&admissionregistrationv1.MutatingWebhookConfiguration{
			ObjectMeta: metav1.ObjectMeta{Name: "mutating"},
			Webhooks: []admissionregistrationv1.MutatingWebhook{{
				Name:         "m.kb.io",
				ClientConfig: admissionregistrationv1.WebhookClientConfig{URL: ptr.To(fmt.Sprintf("https://127.0.0.1:%d/mutate", port))},
			}},
		},
		&admissionregistrationv1.ValidatingWebhookConfiguration{
			ObjectMeta: metav1.ObjectMeta{Name: "validating"},
			Webhooks: []admissionregistrationv1.ValidatingWebhook{{
				Name:         "v.kb.io",
				ClientConfig: admissionregistrationv1.WebhookClientConfig{URL: ptr.To(fmt.Sprintf("https://127.0.0.1:%d/validate", port))},
			}},
		},
	).Build()
	s := &WebhookServer{
		DefaultServer: &webhook.DefaultServer{Options: webhook.Options{Host: "127.0.0.1", Port: port, CertDir: dir}},
		Client:        c,
	}

	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- s.Start(ctx) }()

	deadline := time.Now().Add(time.Second * 10)
	for s.StartedChecker()(nil) != nil {
		select {
		case err := <-stopped:
			t.Fatalf("the server stopped: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("the server has not started: %v", s.StartedChecker()(nil))
		}
		time.Sleep(time.Millisecond * 100)
	}

	newPort := s.Port()
	if newPort == port {
		t.Fatalf("the server is on the port in use %d", port)
	}
	want := []string{
		fmt.Sprintf("https://127.0.0.1:%d/mutate", newPort),
		fmt.Sprintf("https://127.0.0.1:%d/validate", newPort),
	}
	if got := webhookURLs(t, c); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the URLs of the webhooks are %v, want %v", got, want)
	}

	cancel()
	if err := <-stopped; err != nil {
		t.Errorf("the server stopped with %v", err)
	}
}

func TestWebhookServerOtherError(t *testing.T) {
	// no certificate in the directory
	s := &WebhookServer{
		DefaultServer: &webhook.DefaultServer{Options: webhook.Options{Host: "127.0.0.1", Port: 1, CertDir: t.TempDir()}},
		Client:        fake.NewClientBuilder().Build(),
	}
	if err := s.Start(context.Background()); err == nil {
		t.Fatal("the server started without a certificate")
	}
	if s.Port() != 1 {
		t.Errorf("the port is %d, want 1", s.Port())
	}
}
