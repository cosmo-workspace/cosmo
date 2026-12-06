# Traefik

COSMO serves the dashboard and the workspaces through [Traefik](https://traefik.io/traefik/), with the plugin
cosmo-auth of Traefik for the authentication. By default (`traefik.enabled: true`), the chart installs Traefik with
the Traefik chart 43.0.0 (Traefik v3.8) as a subchart, in the namespace `traefik.namespaceOverride` (`cosmo-system`
by default), or in the namespace of the release if that is empty.

## The Traefik of the chart

It serves only the routes of COSMO:

- It serves only the IngressRoutes of the class `cosmo-traefik`, the value of
  `traefik.providers.kubernetesCRD.ingressClass`: with `spec.ingressClassName: cosmo-traefik`, or without it, with
  the annotation `kubernetes.io/ingress.class: cosmo-traefik`. The chart sets both on the IngressRoute of the
  dashboard, and the controller-manager on the IngressRoutes of the workspaces.
- It creates no IngressClass, and does not serve Ingresses.

To serve another application with it, set `spec.ingressClassName: cosmo-traefik` in the IngressRoute of the
application. The annotation works too, but Traefik v3.7 and later log a warning that it is deprecated.

It allows the references across namespaces (`traefik.providers.kubernetesCRD.allowCrossNamespace: true`): the
IngressRoutes of the workspaces, in the namespaces of the users, use the Middlewares `cosmo-auth` and
`cosmo-auth-strip-headers` in the namespace of the release (by default), and the Middlewares
`cosmo-username-headers` in the namespaces of the users that a workspace is shared with. So any IngressRoute of the
class `cosmo-traefik` can use the Services, the Middlewares and the other resources of Traefik in other namespaces
through it. Give the permission to create or change the resources of Traefik (`*.traefik.io`, e.g. IngressRoutes,
Middlewares and TraefikServices) only to trusted people: not to untrusted users of the cluster, nor to the
ServiceAccounts of the workspaces, e.g. with a Role and a RoleBinding in a Template. With the defaults of the
Traefik chart (`rbac.aggregateTo`), the built-in ClusterRoles `edit` and `admin` do not include them.

Its Service is a LoadBalancer on the ports 80 and 443. Point the wildcard record of the domain (`*.<domain>`) to it
(see [GETTING-STARTED.md](../GETTING-STARTED.md)).

## Another Traefik in the cluster

Another Traefik, e.g. the one that k3s (and k3d) installs by default, does not serve the IngressRoutes of COSMO:
without `providers.kubernetesCRD.ingressClass`, Traefik serves only the IngressRoutes without a class or of the class
`traefik`. Traefik older than v3.7 reads only the annotation, which COSMO sets too. And the Traefik of the chart does
not serve the routes of the other one. But:

- Both Services want the ports 80 and 443. On k3s, the ServiceLB gives a port of the nodes to one Service only, so
  the Service of the Traefik of the chart stays `<pending>` with no external IP, and `helm install --wait` of Helm 3
  does not finish until it times out.
- The CRDs of Traefik (`*.traefik.io`) are those of the other Traefik: k3s installs them with its chart
  `traefik-crd`. Helm does not install the CRDs of a chart when they exist, so they stay at the version of the other
  Traefik, which may be older than the Traefik of the chart. With the CRDs older than Traefik v3.7, the API server
  drops `spec.ingressClassName`: then the Traefik of the chart uses the annotation and logs a warning for each
  IngressRoute at each update of its configuration, and the controller-manager updates the IngressRoute of a
  workspace at each reconcile.
- The class filters only the routes (IngressRoutes), not the Middlewares: the other Traefik still loads the
  Middlewares of COSMO, including `cosmo-auth`. If the other Traefik is older than v3.7.17, it puts the values of the
  Secret `cosmo-auth-env` (the keys of the session cookie) into its configuration, and shows them in its API and
  dashboard.

So disable the other Traefik before you install COSMO, e.g. start the servers of k3s with `--disable=traefik` (with
k3d, `k3d cluster create --k3s-arg "--disable=traefik@server:*"`). Or use it for COSMO instead of the Traefik of the
chart, if it is v3.7.17 or later (below).

If the CRDs of the other Traefik are in the cluster when you install COSMO with its Traefik, apply the CRDs of the
chart, as in step 2 of "To upgrade" in [upgrade.md](upgrade.md). The CRDs of k3s have the annotation
`meta.helm.sh/release-name: traefik-crd`:

```sh
kubectl get crd ingressroutes.traefik.io -o jsonpath='{.metadata.annotations.meta\.helm\.sh/release-name}'
```

## Your own Traefik

With `traefik.enabled: false`, the chart installs no Traefik, and COSMO uses a Traefik that you install. The chart
sets no class on the IngressRoutes, so the Traefik must serve the IngressRoutes without a class, as Traefik does when
`providers.kubernetesCRD.ingressClass` is empty (the default).

The Traefik needs:

- Traefik v3.7.17 or later (the Traefik of the chart is v3.8). The Middleware `cosmo-auth` reads its settings from
  the Secret `cosmo-auth-env` with `urn:k8s:secret:`, and Traefik before v3.7.17 shows the values of the Secret in
  its API and dashboard.
- The plugin cosmo-auth of the version of COSMO, which the controller-manager serves. Copy the init container
  `copy-plugins`, the volumes and `experimental.localPlugins` from the values of the subchart in the `values.yaml` of
  the chart (`traefik.deployment.initContainers`, `traefik.deployment.additionalVolumes` and
  `traefik.experimental`). The init container gets the plugin from `https://cosmo-webhook-service/`, the Service of
  the controller-manager in the same namespace: in another namespace, use
  `https://cosmo-webhook-service.<namespace of the release>/`. Traefik loads the plugin only when it starts, so
  restart it after each upgrade of COSMO (step 4 of "To upgrade" in [upgrade.md](upgrade.md)).
- `--serversTransport.insecureSkipVerify=true`, as the dashboard serves with a self-signed certificate. It applies to
  all the backends of the Traefik.
- `providers.kubernetesCRD.allowCrossNamespace: true`, for the Middlewares of COSMO in other namespaces, as with the
  Traefik of the chart (above). Give the permission to create or change the resources of Traefik only to trusted
  people.
- The IngressRoutes of all the namespaces: of the release and of the users (`cosmo-user-*`). Do not limit the
  namespaces of the Traefik (`providers.kubernetesCRD.namespaces`, `rbac.namespaced` of the Traefik chart). It also
  reads the Secret `cosmo-auth-env` in the namespace of the release.
- The entrypoints `web` and `websecure`, or the entrypoints that you set in `dashboard.ingressRoute.entryPoints` and
  `controllerManager.traefikIngressRouteTemplate.entrypoints`.

Keep `providers.kubernetesCRD.allowEmptyServices` false, the default of Traefik (the Traefik chart sets true), so
that a stopped workspace gets 404, as with the Traefik of the chart.
