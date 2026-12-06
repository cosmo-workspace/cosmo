package kosmo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrs "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

func TestClient_WaitUserNamespace(t *testing.T) {
	defer func(d time.Duration) { userNamespaceInterval = d }(userNamespaceInterval)
	userNamespaceInterval = 10 * time.Millisecond

	userNamespace := func(name string) *corev1.Namespace {
		ns := corev1.Namespace{}
		ns.SetName("cosmo-user-" + name)
		return &ns
	}
	deletingNamespace := userNamespace("bob")
	deletingNamespace.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	deletingNamespace.SetFinalizers([]string{"kubernetes"})

	tests := []struct {
		name string
		// the namespace of the user at the start
		namespace *corev1.Namespace
		// the namespace of the user is created after this, if not 0
		createAfter time.Duration
		// the error of Get of the namespace, for this number of times or always if -1
		getErr      error
		getErrTimes int
		timeout     time.Duration
		// the error message contains this. No error if empty
		wantErr string
		// returns well before the timeout
		wantQuick bool
	}{
		{name: "the namespace exists", namespace: userNamespace("bob"), timeout: time.Second},
		{name: "the namespace is created later", createAfter: 100 * time.Millisecond, timeout: 5 * time.Second},
		{name: "Get fails at first", namespace: userNamespace("bob"), getErr: errors.New("temporary error"), getErrTimes: 3,
			timeout: 5 * time.Second},
		{name: "the namespace is not created", timeout: 200 * time.Millisecond,
			wantErr: "reached to timeout in user creation: namespace cosmo-user-bob is not created"},
		{name: "the namespace is being deleted", namespace: deletingNamespace, timeout: 200 * time.Millisecond,
			wantErr: "reached to timeout in user creation: namespace cosmo-user-bob is not created"},
		{name: "Get keeps failing", getErr: errors.New("temporary error"), getErrTimes: -1, timeout: 200 * time.Millisecond,
			wantErr: "namespace cosmo-user-bob is not created: temporary error"},
		{name: "Get is forbidden", getErr: apierrs.NewForbidden(schema.GroupResource{Resource: "namespaces"}, "cosmo-user-bob", errors.New("no permission")),
			getErrTimes: -1, timeout: 5 * time.Second, wantErr: "failed to get namespace cosmo-user-bob", wantQuick: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := fake.NewClientBuilder()
			if tt.namespace != nil {
				builder = builder.WithObjects(tt.namespace.DeepCopy())
			}
			getErrTimes := tt.getErrTimes
			c := NewClient(builder.WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					if getErrTimes != 0 {
						getErrTimes--
						return tt.getErr
					}
					return c.Get(ctx, key, obj, opts...)
				},
			}).Build())

			start := time.Now()
			if tt.createAfter > 0 {
				timer := time.AfterFunc(tt.createAfter, func() {
					if err := c.Create(context.Background(), userNamespace("bob")); err != nil {
						t.Errorf("failed to create the namespace: %v", err)
					}
				})
				defer timer.Stop()
			}

			ctx, cancel := context.WithTimeout(context.Background(), tt.timeout)
			defer cancel()
			err := c.WaitUserNamespace(ctx, "bob")
			elapsed := time.Since(start)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("WaitUserNamespace() error = %v, want an error with %q", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("WaitUserNamespace() error = %v", err)
			}
			if tt.wantQuick && elapsed > tt.timeout/2 {
				t.Errorf("returned after %v, not at once", elapsed)
			}
			if tt.wantErr == "" && getErrTimes > 0 {
				t.Errorf("returned before Get succeeded: %d errors left", getErrTimes)
			}
			if elapsed < tt.createAfter {
				t.Errorf("returned after %v, before the namespace was created after %v", elapsed, tt.createAfter)
			}
		})
	}
}
