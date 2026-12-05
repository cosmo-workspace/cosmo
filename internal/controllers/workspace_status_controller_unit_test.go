package controllers

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

func newFakeSchemeForStatus(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	if err := cosmov1alpha1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	return s
}

func Test_findWorkspace(t *testing.T) {
	ws := &cosmov1alpha1.Workspace{ObjectMeta: metav1.ObjectMeta{Name: "ws1", Namespace: "cosmo-user-alice"}}
	c := fake.NewClientBuilder().WithScheme(newFakeSchemeForStatus(t)).WithObjects(ws).Build()

	tests := []struct {
		name string
		obj  *corev1.Pod
		want []reconcile.Request
	}{
		{
			name: "a pod of the workspace",
			obj: &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "ws1-pod", Namespace: "cosmo-user-alice",
				Labels: map[string]string{cosmov1alpha1.LabelKeyInstanceName: "ws1"}}},
			want: []reconcile.Request{{NamespacedName: types.NamespacedName{Name: "ws1", Namespace: "cosmo-user-alice"}}},
		},
		{
			name: "a pod with the same label in another namespace",
			obj: &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "ws1-pod", Namespace: "cosmo-user-bob",
				Labels: map[string]string{cosmov1alpha1.LabelKeyInstanceName: "ws1"}}},
			want: nil,
		},
		{
			name: "a pod without the label",
			obj:  &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: "cosmo-user-alice"}},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findWorkspace(context.Background(), tt.obj, c)
			if len(got) != len(tt.want) || (len(got) == 1 && got[0] != tt.want[0]) {
				t.Errorf("findWorkspace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWorkspaceStatusReconciler_nilReplicas(t *testing.T) {
	// a Workspace that did not pass the mutating webhook, e.g. with the webhooks disabled
	ws := &cosmov1alpha1.Workspace{ObjectMeta: metav1.ObjectMeta{Name: "ws1", Namespace: "cosmo-user-alice"}}
	s := newFakeSchemeForStatus(t)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(ws).WithStatusSubresource(ws).Build()
	r := &WorkspaceStatusReconciler{Client: c, Recorder: record.NewFakeRecorder(10), Scheme: s}

	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Name: "ws1", Namespace: "cosmo-user-alice"}}); err != nil {
		t.Fatal(err)
	}
	var got cosmov1alpha1.Workspace
	if err := c.Get(context.Background(), types.NamespacedName{Name: "ws1", Namespace: "cosmo-user-alice"}, &got); err != nil {
		t.Fatal(err)
	}
	// no Pod yet, and replicas is 1 when it is not set
	if got.Status.Phase != "Starting" {
		t.Errorf("Status.Phase = %q, want %q", got.Status.Phase, "Starting")
	}
}
