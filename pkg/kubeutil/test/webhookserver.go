package test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"syscall"

	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// maxListenRetries is how many times WebhookServer listens on another port.
const maxListenRetries = 5

// WebhookServer is the webhook server of the tests with envtest.
//
// envtest chooses a free port for the webhooks, and points the webhook configurations to it. Other envtest processes
// do not choose the same port, but another listener on port 0 may get it before the server listens on it, e.g. etcd
// of another envtest suite, which listens on localhost:0 for its peers. Then the server listens on another free port,
// and points the webhook configurations to it.
type WebhookServer struct {
	*webhook.DefaultServer
	// Client updates the webhook configurations.
	Client client.Client

	// mu guards the port of DefaultServer, which Start changes while StartedChecker reads it.
	mu sync.Mutex
}

// NewWebhookServer returns the webhook server on the port of envtest, which updates the webhook configurations
// with c if it listens on another port.
func NewWebhookServer(c client.Client, opts envtest.WebhookInstallOptions) *WebhookServer {
	return &WebhookServer{
		DefaultServer: &webhook.DefaultServer{Options: webhook.Options{
			Host:    opts.LocalServingHost,
			Port:    opts.LocalServingPort,
			CertDir: opts.LocalServingCertDir,
		}},
		Client: c,
	}
}

// Start starts the server. If its port is in use, it listens on another port.
func (s *WebhookServer) Start(ctx context.Context) error {
	for i := 0; ; i++ {
		// Start can run again after it failed to listen. Each try leaves a watcher of the certificate, which
		// stops with ctx.
		err := s.DefaultServer.Start(ctx)
		if !errors.Is(err, syscall.EADDRINUSE) || i == maxListenRetries {
			return err
		}
		port, perr := freePort(s.Options.Host)
		if perr != nil {
			return errors.Join(err, perr)
		}
		logf.FromContext(ctx).Info("the port of the webhooks is in use: listen on another port",
			"error", err.Error(), "port", port)
		if perr := SetWebhookPort(ctx, s.Client, port); perr != nil {
			return errors.Join(err, perr)
		}
		s.mu.Lock()
		s.Options.Port = port
		s.mu.Unlock()
	}
}

// StartedChecker returns a checker which is healthy after the server has started to listen.
func (s *WebhookServer) StartedChecker() healthz.Checker {
	checker := s.DefaultServer.StartedChecker()
	return func(req *http.Request) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		return checker(req)
	}
}

// Port returns the port of the server.
func (s *WebhookServer) Port() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Options.Port
}

// freePort returns a port on the host which is free now.
func freePort(host string) (int, error) {
	l, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// SetWebhookPort sets the port of the URL of all the webhooks with a URL in the cluster, e.g. the ones installed
// by envtest.
func SetWebhookPort(ctx context.Context, c client.Client, port int) error {
	return updateWebhooks(ctx, c, func(cc *admissionregistrationv1.WebhookClientConfig, _ **int32) error {
		if cc.URL == nil {
			return nil
		}
		u, err := url.Parse(*cc.URL)
		if err != nil {
			return err
		}
		u.Host = net.JoinHostPort(u.Hostname(), strconv.Itoa(port))
		cc.URL = ptr.To(u.String())
		return nil
	})
}
