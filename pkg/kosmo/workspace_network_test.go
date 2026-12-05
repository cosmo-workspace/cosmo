package kosmo

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

func TestClient_AddNetworkRule_TargetPortNumber(t *testing.T) {
	// the main rule from the Template maps the port 80 to the target port 8080
	network := []cosmov1alpha1.NetworkRule{
		{CustomHostPrefix: "main", PortNumber: 80, TargetPortNumber: ptr.To(int32(8080)), HTTPPath: "/", Protocol: "http"},
		{CustomHostPrefix: "other", PortNumber: 3000, HTTPPath: "/", Protocol: "http"},
	}
	tests := []struct {
		name  string
		rule  cosmov1alpha1.NetworkRule
		index int
		want  *int32
	}{
		{
			name:  "a new rule with the port of the main rule",
			rule:  cosmov1alpha1.NetworkRule{CustomHostPrefix: "main", PortNumber: 80, HTTPPath: "/api"},
			index: -1,
			want:  ptr.To(int32(8080)),
		},
		{
			name:  "a change of the main rule",
			rule:  cosmov1alpha1.NetworkRule{CustomHostPrefix: "main", PortNumber: 80, HTTPPath: "/", Public: true},
			index: 0,
			want:  ptr.To(int32(8080)),
		},
		{
			name:  "a new rule with the port of a rule without a target port",
			rule:  cosmov1alpha1.NetworkRule{CustomHostPrefix: "other", PortNumber: 3000, HTTPPath: "/api"},
			index: -1,
			want:  nil,
		},
		{
			name:  "a new rule with another port",
			rule:  cosmov1alpha1.NetworkRule{CustomHostPrefix: "new", PortNumber: 9000, HTTPPath: "/"},
			index: -1,
			want:  nil,
		},
		{
			name:  "a change of the port of the main rule",
			rule:  cosmov1alpha1.NetworkRule{CustomHostPrefix: "main", PortNumber: 9000, HTTPPath: "/"},
			index: 0,
			want:  nil,
		},
		{
			name:  "a rule with the target port",
			rule:  cosmov1alpha1.NetworkRule{CustomHostPrefix: "new", PortNumber: 80, TargetPortNumber: ptr.To(int32(8081)), HTTPPath: "/new"},
			index: -1,
			want:  ptr.To(int32(8081)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			if err := clientgoscheme.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}
			if err := cosmov1alpha1.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}
			user := &cosmov1alpha1.User{ObjectMeta: metav1.ObjectMeta{Name: "nwuser"}}
			ws := &cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{Name: "ws", Namespace: cosmov1alpha1.UserNamespace("nwuser")},
				Spec:       cosmov1alpha1.WorkspaceSpec{Network: append([]cosmov1alpha1.NetworkRule(nil), network...)},
			}
			c := NewClient(fake.NewClientBuilder().WithScheme(scheme).WithObjects(user, ws).Build())

			got, err := c.AddNetworkRule(context.Background(), "ws", "nwuser", tt.rule, tt.index)
			if err != nil {
				t.Fatal(err)
			}
			if !ptr.Equal(got.TargetPortNumber, tt.want) {
				t.Errorf("TargetPortNumber = %v, want %v", ptr.Deref(got.TargetPortNumber, -1), ptr.Deref(tt.want, -1))
			}
			stored, err := c.GetWorkspaceByUserName(context.Background(), "ws", "nwuser")
			if err != nil {
				t.Fatal(err)
			}
			i := tt.index
			if i < 0 {
				i = len(stored.Spec.Network) - 1
			}
			if !ptr.Equal(stored.Spec.Network[i].TargetPortNumber, tt.want) {
				t.Errorf("stored TargetPortNumber = %v, want %v", ptr.Deref(stored.Spec.Network[i].TargetPortNumber, -1), ptr.Deref(tt.want, -1))
			}
		})
	}
}
