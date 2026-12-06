package test

import (
	"context"
	"errors"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

// the error of the API server when a webhook did not answer in time
var errWebhookTimeout = apierrors.NewInternalError(errors.New(`failed calling webhook "muser.kb.io": failed to call webhook: ` +
	`Post "https://127.0.0.1:43403/mutate-cosmo-workspace-github-io-v1alpha1-user?timeout=10s": context deadline exceeded`))

func TestIsWebhookTimeout(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "webhook timeout", err: errWebhookTimeout, want: true},
		{name: "webhook timeout of the HTTP client", err: apierrors.NewInternalError(errors.New(`failed calling webhook "muser.kb.io": failed to call webhook: ` +
			`Post "https://127.0.0.1:45929/mutate-cosmo-workspace-github-io-v1alpha1-user?timeout=30s": ` +
			`net/http: request canceled (Client.Timeout exceeded while awaiting headers)`)), want: true},
		{name: "nil", err: nil, want: false},
		{name: "denied by webhook", err: apierrors.NewForbidden(corev1.Resource("configmaps"), "cm", errors.New(`admission webhook "muser.kb.io" denied the request`)), want: false},
		{name: "other internal error", err: apierrors.NewInternalError(errors.New("context deadline exceeded")), want: false},
		// as the API server returns admission.Errored(500, err) of a webhook: no reason, but still an internal error
		{name: "denied by webhook with code 500", err: &apierrors.StatusError{ErrStatus: metav1.Status{
			Status: metav1.StatusFailure, Code: 500,
			Message: `admission webhook "muser.kb.io" denied the request: ` +
				`Get "https://127.0.0.1:38749/apis/cosmo-workspace.github.io/v1alpha1/templates": context deadline exceeded`,
		}}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsWebhookTimeout(tt.err); got != tt.want {
				t.Errorf("IsWebhookTimeout() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWebhookRetryClient(t *testing.T) {
	tests := []struct {
		name      string
		failures  int
		err       error
		timeout   time.Duration
		wantErr   error
		wantCalls int
	}{
		{name: "retry webhook timeouts", failures: 2, err: errWebhookTimeout, timeout: time.Minute, wantErr: nil, wantCalls: 3},
		{name: "no retry of other errors", failures: 2, err: apierrors.NewBadRequest("bad"), timeout: time.Minute, wantErr: apierrors.NewBadRequest("bad"), wantCalls: 1},
		{name: "stop retrying after timeout", failures: 100, err: errWebhookTimeout, timeout: 0, wantErr: errWebhookTimeout, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := WebhookRetryClient{
				Client: fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{
					Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
						calls++
						if calls <= tt.failures {
							return tt.err
						}
						return c.Create(ctx, obj, opts...)
					},
				}).Build(),
				Timeout: tt.timeout,
			}
			err := c.Create(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "cm", Namespace: "default"}})
			if (err == nil) != (tt.wantErr == nil) || (err != nil && err.Error() != tt.wantErr.Error()) {
				t.Errorf("Create() error = %v, want %v", err, tt.wantErr)
			}
			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
			}
		})
	}
}
