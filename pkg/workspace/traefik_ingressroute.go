package workspace

import (
	"fmt"
	"strings"

	traefikv1 "github.com/cosmo-workspace/cosmo/third_party/traefik/v1alpha1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/instance"
)

// IngressClassAnnotation is the annotation which Traefik older than v3.7 reads to select the IngressRoutes it serves.
// The later versions read spec.ingressClassName first, and log a warning for the annotation only without it.
const IngressClassAnnotation = "kubernetes.io/ingress.class"

type TraefikIngressRouteConfig struct {
	// Entrypoints is the entrypoint of traefik ingress route
	Entrypoints []string
	// TLS is the TLS of traefik ingress route
	TLS *traefikv1.TLS
	// AuthenMiddleware is the name and namespace of middleware for cosmo-auth
	// Namespace must be the same as where trafik LB is running
	AuthenMiddleware traefikv1.MiddlewareRef
	// UserNameHeaderMiddlewareName is the name of middleware for username header
	// Namespace must be empty to be the same as the workspace
	UserNameHeaderMiddleware traefikv1.MiddlewareRef
	// StripHeadersMiddleware is the name and namespace of middleware for cosmo-auth
	// to remove the username headers sent by clients
	// Namespace must be the same as where traefik LB is running
	StripHeadersMiddleware traefikv1.MiddlewareRef

	// IngressClass is the class of the IngressRoute, which tells which Traefik serves it
	// (providers.kubernetesCRD.ingressClass of Traefik). It is set in spec.ingressClassName, which Traefik v3.7 and
	// later read, and in the annotation kubernetes.io/ingress.class, which the older versions read. Empty not to set
	// them.
	IngressClass string

	// HostBase is a base of hostname
	HostBase string
	// Domain is a domain of hostname
	Domain string
}

func (c *TraefikIngressRouteConfig) PatchTraefikIngressRouteAsDesired(ir *traefikv1.IngressRoute, ws cosmov1alpha1.Workspace, scheme *runtime.Scheme) error {
	// metadata
	cosmov1alpha1.SetControllerManaged(ir)

	// metadata.annotations and spec.ingressClassName: remove the class when it is not set, e.g. after the Traefik of
	// COSMO is disabled
	ann := ir.GetAnnotations()
	if c.IngressClass != "" {
		if ann == nil {
			ann = make(map[string]string)
		}
		ann[IngressClassAnnotation] = c.IngressClass
		ir.SetAnnotations(ann)
		ir.Spec.IngressClassName = ptr.To(c.IngressClass)
	} else {
		delete(ann, IngressClassAnnotation)
		ir.Spec.IngressClassName = nil
	}

	// spec.entrypoints
	ir.Spec.EntryPoints = c.Entrypoints

	// spec.tls
	ir.Spec.TLS = c.TLS

	// spec.routes
	routes := make([]traefikv1.Route, 0, len(ws.Spec.Network))
	for _, netRule := range ws.Spec.Network {
		traefikRule := c.TraefikRoute(netRule, ws)
		routes = append(routes, traefikRule)
	}
	ir.Spec.Routes = routes

	if err := cosmov1alpha1.SetOwnerReferenceIfNotKeepPolicy(&ws, ir, scheme); err != nil {
		return fmt.Errorf("failed to set owner reference: %w", err)
	}
	return nil
}

func (c *TraefikIngressRouteConfig) TraefikRoute(r cosmov1alpha1.NetworkRule, ws cosmov1alpha1.Workspace) traefikv1.Route {
	matches := []string{}

	matches = append(matches, fmt.Sprintf("Host(`%s`)", cosmov1alpha1.GenHost(c.HostBase, c.Domain, r.HostPrefix(), ws)))

	if r.HTTPPath != "" && r.HTTPPath != "/" {
		matches = append(matches, fmt.Sprintf("PathPrefix(`%s`)", r.HTTPPath))
	}
	match := strings.Join(matches[:], " && ")

	middlewares := make([]traefikv1.MiddlewareRef, 0)
	if !r.Public {
		// at first remove the username headers sent by clients, as cosmo-auth trusts them
		middlewares = append(middlewares, c.StripHeadersMiddleware)
		// then apply allowed user's middlewares to set the header X-Cosmo-UserName-${User}
		for _, allowedUser := range r.AllowedUsers {
			ref := traefikv1.MiddlewareRef{
				Name:      c.UserNameHeaderMiddleware.Name,
				Namespace: cosmov1alpha1.UserNamespace(allowedUser),
			}
			middlewares = append(middlewares, ref)
		}
		// at last apply owner's middleware to override the header X-Cosmo-UserName.
		middlewares = append(middlewares, c.UserNameHeaderMiddleware, c.AuthenMiddleware)
	}

	backendSvcName := instance.InstanceResourceName(ws.Name, ws.Status.Config.ServiceName)

	// No priority: Traefik gives a route the length of its rule, so a route with a path (e.g. `/api`) comes before the
	// route of the same host without one (`/`). A fixed priority made them equal, and the order of the two random.
	return traefikv1.Route{
		Kind:  "Rule",
		Match: match,
		Services: []traefikv1.Service{
			{
				LoadBalancerSpec: traefikv1.LoadBalancerSpec{
					Kind:   "Service",
					Name:   backendSvcName,
					Port:   intstr.FromInt(int(r.PortNumber)),
					Scheme: "http",
				},
			},
		},
		Middlewares: middlewares,
	}
}
