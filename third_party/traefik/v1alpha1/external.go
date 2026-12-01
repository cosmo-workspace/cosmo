// Copied from github.com/traefik/traefik/v3 v3.8.0 (MIT License, see ../LICENSE.md):
// the types of other packages of Traefik used by the IngressRoute types,
// with only the fields serialized to JSON.

package v1alpha1

// Domain holds a domain name with SANs.
// From pkg/types/domains.go.
type Domain struct {
	// Main defines the main domain name.
	Main string `json:"main,omitempty"`
	// SANs defines the subject alternative domain names.
	SANs []string `json:"sans,omitempty"`
}

// Sticky holds the sticky configuration.
// From pkg/config/dynamic/http_config.go.
type Sticky struct {
	// Cookie defines the sticky cookie configuration.
	Cookie *Cookie `json:"cookie,omitempty"`
}

// Cookie holds the sticky configuration based on cookie.
// From pkg/config/dynamic/http_config.go.
type Cookie struct {
	// Name defines the Cookie name.
	Name string `json:"name,omitempty"`
	// Secure defines whether the cookie can only be transmitted over an encrypted connection (i.e. HTTPS).
	Secure bool `json:"secure,omitempty"`
	// HTTPOnly defines whether the cookie can be accessed by client-side APIs, such as JavaScript.
	HTTPOnly bool `json:"httpOnly,omitempty"`
	// SameSite defines the same site policy.
	// +kubebuilder:validation:Enum=none;lax;strict;None;Lax;Strict
	SameSite string `json:"sameSite,omitempty"`
	// MaxAge defines the number of seconds until the cookie expires.
	MaxAge int `json:"maxAge,omitempty"`
	// Path defines the path that must exist in the requested URL for the browser to send the Cookie header.
	Path *string `json:"path,omitempty"`
	// Domain defines the host to which the cookie will be sent.
	Domain string `json:"domain,omitempty"`
}

// BalancerStrategy is a strategy of load balancing.
// From pkg/config/dynamic/http_config.go.
type BalancerStrategy string

// TracingVerbosity is a verbosity of tracing.
// From pkg/observability/types/tracing.go.
type TracingVerbosity string
