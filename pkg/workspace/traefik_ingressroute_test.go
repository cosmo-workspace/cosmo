package workspace

import (
	"testing"

	traefikv1 "github.com/cosmo-workspace/cosmo/third_party/traefik/v1alpha1"
	"github.com/gkampitakis/go-snaps/snaps"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

func TestTraefikIngressRouteConfig_PatchTraefikIngressRouteAsDesired(t *testing.T) {
	utilruntime.Must(cosmov1alpha1.AddToScheme(scheme.Scheme))
	type fields struct {
		Entrypoints              []string
		TLS                      *traefikv1.TLS
		AuthenMiddleware         traefikv1.MiddlewareRef
		UserNameHeaderMiddleware traefikv1.MiddlewareRef
		StripHeadersMiddleware   traefikv1.MiddlewareRef
		IngressClass             string
	}
	type args struct {
		ir     *traefikv1.IngressRoute
		ws     cosmov1alpha1.Workspace
		scheme *runtime.Scheme
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "ok",
			fields: fields{
				Entrypoints: []string{"web", "websecure"},
				TLS:         nil,
				AuthenMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth",
					Namespace: "cosmo-system",
				},
				UserNameHeaderMiddleware: traefikv1.MiddlewareRef{
					Name: "userNameHeader",
				},
				StripHeadersMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth-strip-headers",
					Namespace: "cosmo-system",
				},
			},
			args: args{
				ir: &traefikv1.IngressRoute{},
				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Spec: cosmov1alpha1.WorkspaceSpec{
						Network: []cosmov1alpha1.NetworkRule{
							{
								PortNumber:       8080,
								HTTPPath:         "/",
								CustomHostPrefix: "main",
								TargetPortNumber: ptr.To(int32(18080)),
								Public:           false,
							},
							{
								PortNumber: 8080,
								HTTPPath:   "/",
								Public:     true,
							},
							{
								PortNumber: 8080,
								HTTPPath:   "/dev",
								Public:     false,
							},
						},
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "svc",
						},
					},
				},
				scheme: nil,
			},
			wantErr: false,
		},
		{
			name: "ingress class",
			fields: fields{
				Entrypoints:  []string{"web", "websecure"},
				IngressClass: "cosmo-traefik",
			},
			args: args{
				ir: &traefikv1.IngressRoute{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{"example.com/keep": "true"},
					},
				},
				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Spec: cosmov1alpha1.WorkspaceSpec{
						Network: []cosmov1alpha1.NetworkRule{
							{
								PortNumber: 8080,
								HTTPPath:   "/",
								Public:     true,
							},
						},
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "svc",
						},
					},
				},
			},
		},
		{
			name: "ingress class without annotations",
			fields: fields{
				Entrypoints:  []string{"web", "websecure"},
				IngressClass: "cosmo-traefik",
			},
			args: args{
				ir: &traefikv1.IngressRoute{},
				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Spec: cosmov1alpha1.WorkspaceSpec{
						Network: []cosmov1alpha1.NetworkRule{
							{
								PortNumber: 8080,
								HTTPPath:   "/",
								Public:     true,
							},
						},
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "svc",
						},
					},
				},
			},
		},
		{
			name: "no ingress class removes the class",
			fields: fields{
				Entrypoints: []string{"web", "websecure"},
			},
			args: args{
				ir: &traefikv1.IngressRoute{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{
							"example.com/keep":            "true",
							"kubernetes.io/ingress.class": "cosmo-traefik",
						},
					},
					Spec: traefikv1.IngressRouteSpec{IngressClassName: ptr.To("cosmo-traefik")},
				},
				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Spec: cosmov1alpha1.WorkspaceSpec{
						Network: []cosmov1alpha1.NetworkRule{
							{
								PortNumber: 8080,
								HTTPPath:   "/",
								Public:     true,
							},
						},
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "svc",
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &TraefikIngressRouteConfig{
				Entrypoints:              tt.fields.Entrypoints,
				TLS:                      tt.fields.TLS,
				AuthenMiddleware:         tt.fields.AuthenMiddleware,
				UserNameHeaderMiddleware: tt.fields.UserNameHeaderMiddleware,
				StripHeadersMiddleware:   tt.fields.StripHeadersMiddleware,
				IngressClass:             tt.fields.IngressClass,
			}
			if err := c.PatchTraefikIngressRouteAsDesired(tt.args.ir, tt.args.ws, tt.args.scheme); (err != nil) != tt.wantErr {
				t.Errorf("TraefikIngressRouteConfig.PatchTraefikIngressRouteAsDesired() error = %v, wantErr %v", err, tt.wantErr)
			}
			snaps.MatchJSON(t, tt.args.ir)
		})
	}
}

func TestTraefikIngressRouteConfig_TraefikRoute(t *testing.T) {
	type fields struct {
		Entrypoints              []string
		TLS                      *traefikv1.TLS
		AuthenMiddleware         traefikv1.MiddlewareRef
		UserNameHeaderMiddleware traefikv1.MiddlewareRef
		StripHeadersMiddleware   traefikv1.MiddlewareRef
	}
	type args struct {
		r  cosmov1alpha1.NetworkRule
		ws cosmov1alpha1.Workspace
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		{
			name: "default",
			fields: fields{
				AuthenMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth",
					Namespace: "cosmo-system",
				},
				UserNameHeaderMiddleware: traefikv1.MiddlewareRef{
					Name: "userNameHeader",
				},
				StripHeadersMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth-strip-headers",
					Namespace: "cosmo-system",
				},
			},
			args: args{
				r: cosmov1alpha1.NetworkRule{
					PortNumber: 8080,
					HTTPPath:   "/",
					Public:     false,
				},
				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "backend-svc-name",
						},
					},
				},
			},
		},
		{
			name: "allowed users",
			fields: fields{
				AuthenMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth",
					Namespace: "cosmo-system",
				},
				UserNameHeaderMiddleware: traefikv1.MiddlewareRef{
					Name: "userNameHeader",
				},
				StripHeadersMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth-strip-headers",
					Namespace: "cosmo-system",
				},
			},
			args: args{
				r: cosmov1alpha1.NetworkRule{
					PortNumber:   8080,
					HTTPPath:     "/",
					Public:       false,
					AllowedUsers: []string{"user-a", "user-b"},
				},
				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "backend-svc-name",
						},
					},
				},
			},
		},
		{
			name: "no hostname",
			fields: fields{
				AuthenMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth",
					Namespace: "cosmo-system",
				},
				UserNameHeaderMiddleware: traefikv1.MiddlewareRef{
					Name: "userNameHeader",
				},
				StripHeadersMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth-strip-headers",
					Namespace: "cosmo-system",
				},
			},
			args: args{
				r: cosmov1alpha1.NetworkRule{
					PortNumber: 8080,
					HTTPPath:   "/path",
					Public:     false,
				},

				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "backend-svc-name",
						},
					},
				},
			},
		},
		{
			name: "public",
			fields: fields{
				AuthenMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth",
					Namespace: "cosmo-system",
				},
				UserNameHeaderMiddleware: traefikv1.MiddlewareRef{
					Name: "userNameHeader",
				},
				StripHeadersMiddleware: traefikv1.MiddlewareRef{
					Name:      "cosmo-auth-strip-headers",
					Namespace: "cosmo-system",
				},
			},
			args: args{
				r: cosmov1alpha1.NetworkRule{
					PortNumber: 8080,
					HTTPPath:   "/path",
					Public:     true,
				},

				ws: cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Status: cosmov1alpha1.WorkspaceStatus{
						Config: cosmov1alpha1.Config{
							ServiceName: "backend-svc-name",
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &TraefikIngressRouteConfig{
				Entrypoints:              tt.fields.Entrypoints,
				TLS:                      tt.fields.TLS,
				AuthenMiddleware:         tt.fields.AuthenMiddleware,
				UserNameHeaderMiddleware: tt.fields.UserNameHeaderMiddleware,
				StripHeadersMiddleware:   tt.fields.StripHeadersMiddleware,
			}
			got := c.TraefikRoute(tt.args.r, tt.args.ws)
			snaps.MatchJSON(t, got)
		})
	}
}
