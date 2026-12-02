# Types of Traefik

`v1alpha1/` has the Go types of the `IngressRoute` of Traefik (`traefik.io/v1alpha1`), which COSMO creates for the workspaces.

Traefik publishes these types only in its main module `github.com/traefik/traefik/v3`, which is not made to be imported as a library: the package of the types depends on other packages of Traefik and brings many dependencies, and v3.7 and later cannot be imported at all (they replace a submodule with a local directory). So the types are copied here.

- Source: `github.com/traefik/traefik/v3` v3.8.0 (the Traefik bundled with the chart), `pkg/provider/kubernetes/crd/traefikio/v1alpha1/` (`ingressroute.go`, `register.go`).
- License: MIT, `LICENSE.md` of Traefik.
- Changes:
  - The types of other packages of Traefik (`types.Domain`, `dynamic.Sticky`, `dynamic.Cookie`, `dynamic.BalancerStrategy` and the tracing verbosity) are copied into `v1alpha1/external.go`, with only the fields serialized to JSON.
  - Only `IngressRoute` and `IngressRouteList` are registered to the scheme.
  - `zz_generated.deepcopy.go` is generated with controller-gen (`make generate`).

All the fields of `IngressRoute` are kept, so that reading and updating an existing `IngressRoute` keeps the fields that COSMO does not set. When the chart bundles a newer Traefik, compare `ingressroute.go` with the new version and copy the changes.
