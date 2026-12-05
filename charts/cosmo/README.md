[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/cosmo)](https://artifacthub.io/packages/search?repo=cosmo)

# COSMO
helm chart for [COSMO](https://github.com/cosmo-workspace/cosmo)

For general installation instructions, see [GETTING-STARTED.md](https://github.com/cosmo-workspace/cosmo/blob/main/docs/GETTING-STARTED.md).
To upgrade, see [upgrade.md](https://github.com/cosmo-workspace/cosmo/blob/main/docs/admin/upgrade.md): `helm upgrade`
does not update the CRDs, and `--reuse-values` fails from 1.0.0-rc8.

## Install options

Example

```sh
helm upgrade --install -n cosmo-system --create-namespace cosmo cosmo/cosmo \
  --set domain=example.com
```

## Values

See also [`values.yaml`](https://github.com/cosmo-workspace/cosmo/blob/main/charts/cosmo/values.yaml).
The chart also reads `controllerManager.podLabels` and `dashboard.podLabels` (the labels of the Pods), which are not
in `values.yaml`.

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| domain | string | `nil` | The domain of COSMO. The dashboard and the workspaces are served on its subdomains. |
| urlbase.protocol | string | `"https"` | The protocol of the URLs of the workspaces, `http` or `https`. `http` (or `dashboard.tls.enabled=false`) also removes the Secure attribute of the session cookie of the dashboard. |
| urlbase.host | string | `"{{NETRULE}}-{{WORKSPACE}}-{{USER}}"` | The template of the host names of the workspaces. It must include `{{NETRULE}}`, `{{WORKSPACE}}` and `{{USER}}`, so that the URL of each workspace is unique. |
| nameOverride | string | `""` | The name in the label `app.kubernetes.io/name` of the resources (default: `cosmo`). Set it only at the first install: it is also in the selectors of the Deployments, which cannot be changed. |
| fullnameOverride | string | `""` | The common name of the certificates of the webhooks and the dashboard that the chart makes when `certManager.enabled` is false (default: the release name, followed by `-` and `nameOverride` or `cosmo` unless it contains that name). The chart keeps the certificates in the existing Secrets, so it takes effect only when they do not exist, e.g. at the first install. |
| controllerManager.image.repository | string | `"ghcr.io/cosmo-workspace/cosmo-controller-manager"` | The image of the controller-manager |
| controllerManager.image.pullPolicy | string | `"IfNotPresent"` | The pull policy of the image |
| controllerManager.image.tag | string | `""` | Overrides the image tag whose default is the chart appVersion. |
| controllerManager.replicaCount | int | `1` | The number of the Pods of the controller-manager |
| controllerManager.imagePullSecrets | list | `[]` | The image pull secrets of the Pods |
| controllerManager.serviceAccount.create | bool | `true` | Specifies whether a service account should be created |
| controllerManager.serviceAccount.annotations | object | `{}` | Annotations to add to the service account |
| controllerManager.serviceAccount.name | string | `"cosmo-controller-manager"` | The name of the service account to use. |
| controllerManager.podAnnotations | object | `{}` | Annotations of the Pods |
| controllerManager.podSecurityContext | object | `{"runAsNonRoot":true}` | The security context of the Pods |
| controllerManager.securityContext | object | `{"allowPrivilegeEscalation":false}` | The security context of the container |
| controllerManager.resources | object | `{"limits":{"cpu":"500m","memory":"256Mi"},"requests":{"cpu":"100m","memory":"20Mi"}}` | The resources of the container |
| controllerManager.nodeSelector | object | `{}` | The node selector of the Pods |
| controllerManager.tolerations | list | `[]` | The tolerations of the Pods |
| controllerManager.affinity | object | `{}` | The affinity of the Pods |
| controllerManager.logging.level | string | `"info"` | The log level (`--zap-log-level`): `debug`, `info`, `error`, `panic`, or an integer greater than 0 for more detailed logs. `debug` and the integers also enable the development mode of the logger (`--zap-devel`: the console format and stack traces on warnings). |
| controllerManager.logging.timeEncoding | string | `"iso8601"` | The time encoding of the logs (`iso8601`, `epoch`, `millis`, `nanos`, `rfc3339` or `rfc3339nano`) |
| controllerManager.webhook.enabled | bool | `true` | Enables the admission webhooks |
| controllerManager.webhook.port | int | `9443` | The port of the webhook server. With `hostNetwork: true`, set a port available on the hosts. |
| controllerManager.hostNetwork | bool | `false` | Runs the controller-manager in the host network. Set true if the kube-apiserver cannot reach the webhook endpoint (e.g. with a custom CNI). |
| controllerManager.dnsPolicy | string | `nil` | The DNS policy of the Pods. For instance, with the cilium CNI and certain settings, one may need to set `hostNetwork: true`, and the webhooks won't work unless `dnsPolicy` is `ClusterFirstWithHostNet`. See https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/#pod-s-dns-policy |
| controllerManager.healthz.enabled | bool | `true` | Enables the health probes |
| controllerManager.healthz.port | int | `8081` | The port of the health probes |
| controllerManager.metrics.enabled | bool | `true` | Enables the metrics |
| controllerManager.metrics.secure | bool | `true` | Serve the metrics with HTTPS (self-signed certificate) and allow only requests with a bearer token permitted to get /metrics, e.g. of a ServiceAccount bound to the ClusterRole `cosmo-metrics-reader`. Set false to serve them with HTTP and no authentication. |
| controllerManager.metrics.port | int | `8443` | The port of the controller-manager and the Service `cosmo-controller-manager-metrics-service` |
| controllerManager.localRunTest.enabled | bool | `false` | For the development of COSMO: sends the webhook requests to a controller-manager outside the cluster |
| controllerManager.localRunTest.webhookEndpoint.ip | string | `"127.0.0.1"` | For the development of COSMO: the IP address of the controller-manager outside the cluster |
| controllerManager.localRunTest.webhookEndpoint.port | int | `9443` | For the development of COSMO: the webhook port of the controller-manager outside the cluster |
| controllerManager.traefikIngressRouteTemplate.entrypoints | list | `["web","websecure"]` | The entry points of Traefik for the workspaces |
| controllerManager.traefikIngressRouteTemplate.namespace | string | `nil` | The namespace of the middlewares `auth` and `stripHeaders`. If empty, the namespace of the release, where the chart creates them. |
| controllerManager.traefikIngressRouteTemplate.middlewares.auth | string | `"cosmo-auth"` | The name of the Middleware that authenticates the users of the workspaces (the plugin cosmo-auth) |
| controllerManager.traefikIngressRouteTemplate.middlewares.usernameHeader | string | `"cosmo-username-headers"` | The name of the Middlewares that add the user name headers. The default UserAddon creates one in the namespace of each user. |
| controllerManager.traefikIngressRouteTemplate.middlewares.stripHeaders | string | `"cosmo-auth-strip-headers"` | The name of the Middleware that removes the user name headers sent by clients. It must be the plugin `cosmoauth` with `stripUserNameHeaders` (as cosmo-auth-strip-headers), which also makes `auth` deny the requests without the user name header. It must be in the same namespace as `auth`. |
| dashboard.image.repository | string | `"ghcr.io/cosmo-workspace/cosmo-dashboard"` | The image of the dashboard |
| dashboard.image.pullPolicy | string | `"IfNotPresent"` | The pull policy of the image |
| dashboard.image.tag | string | `""` | Overrides the image tag whose default is the chart appVersion. |
| dashboard.replicaCount | int | `1` | The number of the Pods of the dashboard |
| dashboard.imagePullSecrets | list | `[]` | The image pull secrets of the Pods |
| dashboard.serviceAccount.create | bool | `true` | Specifies whether a service account should be created |
| dashboard.serviceAccount.annotations | object | `{}` | Annotations to add to the service account |
| dashboard.serviceAccount.name | string | `"cosmo-dashboard"` | The name of the service account to use. |
| dashboard.podAnnotations | object | `{}` | Annotations of the Pods |
| dashboard.podSecurityContext | object | `{}` | The security context of the Pods |
| dashboard.securityContext | object | `{}` | The security context of the container |
| dashboard.service.type | string | `"ClusterIP"` | The type of the Service |
| dashboard.service.port | int | `8443` | The port of the Service and the dashboard. cosmoctl in the workspaces uses the port 8443 unless `COSMO_DASHBOARD_PORT` is set in the workspaces. |
| dashboard.ingressRoute.enabled | bool | `true` | Creates the Traefik IngressRoute of the dashboard |
| dashboard.ingressRoute.annotations | object | `{}` | Annotations of the IngressRoute. With the Traefik of the chart, the chart sets the annotation `kubernetes.io/ingress.class` (and `spec.ingressClassName`) to `traefik.providers.kubernetesCRD.ingressClass`, which tells the Traefik to serve it, over the value given here. |
| dashboard.ingressRoute.host | string | `"dashboard"` | The host name of the dashboard, a subdomain of `domain` |
| dashboard.ingressRoute.entryPoints | list | `["web","websecure"]` | The entry points of Traefik for the dashboard |
| dashboard.ingressRoute.middlewares | list | `[{"name":"cosmo-auth"}]` | The middlewares of the route of the IngressRoute for the paths other than the UI (`/`, `/logo`, `/assets/`), the AuthService and the WebAuthnService |
| dashboard.tls.enabled | bool | `true` | Serves the dashboard with HTTPS |
| dashboard.inclusterServer.port | int | `8080` | The port of the HTTP server in the cluster, from which cosmoctl in the workspaces gets the CA certificate of the dashboard. `0` disables the server. cosmoctl uses the port 8080 unless `COSMO_DASHBOARD_INCLUSTER_PORT` is set in the workspaces. The server is not started when `dashboard.tls.enabled` is false: without TLS there is no certificate to serve, and cosmoctl in the workspaces cannot log in with their service accounts, which needs HTTPS. |
| dashboard.resources | object | `{"limits":{"cpu":"100m","memory":"128Mi"},"requests":{"cpu":"100m","memory":"20Mi"}}` | The resources of the container |
| dashboard.nodeSelector | object | `{}` | The node selector of the Pods |
| dashboard.tolerations | list | `[]` | The tolerations of the Pods |
| dashboard.affinity | object | `{}` | The affinity of the Pods |
| dashboard.logging.level | string | `"info"` | The log level (`--zap-log-level`): `debug`, `info`, `error`, `panic`, or an integer greater than 0 for more detailed logs. `debug` and the integers also enable the development mode of the logger (`--zap-devel`: the console format and stack traces on warnings). |
| dashboard.logging.timeEncoding | string | `"iso8601"` | The time encoding of the logs (`iso8601`, `epoch`, `millis`, `nanos`, `rfc3339` or `rfc3339nano`) |
| dashboard.gracefulShutdownSeconds | int | `10` | The seconds to wait for the requests in progress on shutdown |
| dashboard.responseTimeoutSeconds | int | `5` | The timeout of the responses in seconds |
| dashboard.session.maxMinutes | int | `720` | The timeout of the sessions in minutes |
| dashboard.session.secretKeys.immutable | bool | `false` | Makes the Secret cosmo-auth-env immutable. It is changed only by deleting it and upgrading again, e.g. to regenerate the keys or to set this false. After that, restart the dashboard with no pod of it left, e.g. scale it to 0 and back: a node may give the old values of an immutable Secret to a new pod while another pod uses the Secret, and then the dashboard uses the old keys and Traefik the new ones, and nobody can sign in. |
| dashboard.session.secretKeys.COOKIE_HASHKEY | string | `nil` | The hash key of the session cookies, base64-encoded. Generated when empty. |
| dashboard.session.secretKeys.COOKIE_BLOCKKEY | string | `nil` | The block (encryption) key of the session cookies, base64-encoded. Generated when empty. |
| dashboard.session.secretKeys.COOKIE_SESSION_NAME | string | `nil` | The name of the session cookies, base64-encoded. Generated when empty. |
| dashboard.additionalEventRegardingRules | list | `[]` | More resources whose events the dashboard links to the workspaces, as rules of a ClusterRole without verbs (e.g. `[{apiGroups: [apps], resources: [statefulsets]}]`). The dashboard gets the object of an event (regarding) to read the label of its instance, which needs `get` on its resource. The chart allows only the resources that the Templates usually create: pods, services, configmaps, serviceaccounts, persistentvolumeclaims and resourcequotas; deployments and replicasets of apps; ingressroutes of traefik.io; and the resources of COSMO. Add the others that your Templates create; their events are not linked to the workspaces without it. |
| dashboard.auth.ldap.enabled | bool | `false` | Enables the LDAP authentication |
| dashboard.auth.ldap.url | string | `"ldap://example.com:389"` | The URL of the LDAP server, `ldap://` or `ldaps://` |
| dashboard.auth.ldap.tls.insecureSkipVerify | bool | `false` | Skips the verification of the certificate of the LDAP server |
| dashboard.auth.ldap.tls.secretName | string | `""` | The Secret with the CA certificate (`ca.crt`) of the LDAP server |
| dashboard.auth.ldap.tls.startTls | bool | `false` | Uses StartTLS |
| dashboard.auth.ldap.bindDn | string | `""` | Bind mode: the DN to bind as, e.g. `uid=%s,ou=users,dc=example,dc=com`. `%s` is replaced by the user ID. |
| dashboard.auth.ldap.searchBindDN | string | `""` | Search mode: the DN to bind as for the search, e.g. `cn=admin,dc=example,dc=com` |
| dashboard.auth.ldap.searchBindPassword | string | `""` | Search mode: the password of `searchBindDN` |
| dashboard.auth.ldap.searchBaseDN | string | `""` | Search mode: the base DN of the search, e.g. `dc=example,dc=com` |
| dashboard.auth.ldap.searchFilter | string | `""` | Search mode: the filter of the search, e.g. `(sAMAccountname=%s)`. `%s` is replaced by the user ID. |
| dashboard.auth.ldap.searchBindPasswordSecret.name | string | `""` | Search mode: the name of an existing Secret in the namespace of COSMO with the password of `searchBindDN`, used instead of `searchBindPassword`. If empty, the chart keeps `searchBindPassword` in the Secret `cosmo-ldap-search-password`. The dashboard gets the password from the Secret, not from its command line. When you change the password in your own Secret, restart the dashboard (`kubectl rollout restart deployment cosmo-dashboard -n <the namespace of COSMO>`). |
| dashboard.auth.ldap.searchBindPasswordSecret.key | string | `"password"` | Search mode: the key of the password in the Secret `searchBindPasswordSecret.name` |
| dashboard.localRunTest.enabled | bool | `false` | For the development of COSMO: sends the requests to the dashboard and the UI outside the cluster |
| dashboard.localRunTest.dashboardEndpoint.ip | string | `"127.0.0.1"` | For the development of COSMO: the IP address of the dashboard outside the cluster |
| dashboard.localRunTest.dashboardEndpoint.uiServerPort | int | `3000` | For the development of COSMO: the port of the dev server of the UI |
| dashboard.localRunTest.dashboardEndpoint.serverPort | int | `8443` | For the development of COSMO: the port of the dashboard outside the cluster |
| certManager.enabled | bool | `true` | Uses cert-manager for the certificates of the webhooks and the dashboard (https://cert-manager.io/docs/installation/helm/). If false, the chart generates them. |
| certManager.issuer.create | bool | `true` | Creates the self-signed issuer |
| certManager.issuer.clusterIssuer | bool | `false` | Makes the issuer a ClusterIssuer |
| certManager.issuer.name | string | `"cosmo-selfsigned-issuer"` | The name of the issuer |
| installDefaultUserAddon | bool | `true` | Installs the default UserAddon template `cosmo-username-headers`. Set false if an error like `ensure CRDs are installed first` occurs, e.g. on a dry run. |
| cosmoAuth.logging.level | string | `"info"` | The log level of the Traefik plugin cosmo-auth: `error`, `info` or `debug`. A new level takes effect when Traefik loads the Middleware again, without a restart. |
| traefik.enabled | bool | `true` | Installs Traefik (the chart https://github.com/traefik/traefik-helm-chart) with the plugin cosmo-auth. When you set false and use your own Traefik, it must be v3.7.17 or later (the chart uses v3.8). The middleware cosmo-auth reads its settings from the secret cosmo-auth-env with `urn:k8s:secret:`, and the older versions show the values of the secret in the API and the dashboard of Traefik. |
| traefik.namespaceOverride | string | `"cosmo-system"` | The namespace of Traefik. Set the namespace of the release (the same namespace as the controller-manager and the dashboard), or empty. |
| traefik.experimental | object | See values.yaml | Do not change the entry `cosmoauth` of `localPlugins`: it loads the plugin cosmoauth (cosmo-auth) from the volume local-plugins, where the init container copy-plugins extracts the plugins downloaded from the controller-manager. The Traefik chart adds the volume mount and the argument of the plugin. Only the directory of cosmoauth is mounted (another local plugin needs an entry of its own). Traefik does not write into the volume local-plugins. The plugins of the catalog (`experimental.plugins`) can be added: Traefik downloads them into /plugins-storage, and the Traefik chart adds the volume `plugins` and its mount by itself, unless `deployment.additionalVolumes` has a volume `plugins` (e.g. one kept from older values). Then either remove the volume and any mount at /plugins-storage in `additionalVolumeMounts`, so that the Traefik chart adds both, or keep the volume with its mount at /plugins-storage in `additionalVolumeMounts`. |
| traefik.deployment | object | See values.yaml | Do not change `initContainers`, and keep the volume local-plugins in `additionalVolumes` (a list in your values replaces the whole list): the init container copy-plugins downloads the plugin cosmo-auth from the controller-manager into the volume local-plugins, which `experimental.localPlugins` mounts. The other keys of the Deployment of the Traefik chart (e.g. `replicas`) can be set. |
| traefik.additionalArguments | list | `["--serversTransport.insecureSkipVerify=true"]` | Do not change. Skips the verification of the certificates of all the HTTPS backends, e.g. the self-signed certificate of the dashboard with `dashboard.tls.enabled`. |
| traefik.ingressClass | object | See values.yaml | Creates no IngressClass, as this Traefik serves no Ingress (see `traefik.providers`). |
| traefik.providers | object | See values.yaml | The providers of Traefik. COSMO uses the IngressRoutes in the namespaces of the users. So that this Traefik and another Traefik in the cluster (e.g. the one of k3s) do not serve the routes of each other, this Traefik serves no Ingress, and only the IngressRoutes of the class `kubernetesCRD.ingressClass` (`spec.ingressClassName`, or the annotation `kubernetes.io/ingress.class` without it, the only one that Traefik older than v3.7 reads), which the chart and the controller-manager set on the IngressRoutes of the dashboard and the workspaces. `kubernetesCRD.allowCrossNamespace` allows the references across namespaces, for the Middlewares of COSMO (see docs/admin/traefik.md). A stopped workspace (a service without endpoints) gets no route (404), as Traefik does by default. |
| traefik.global.sendAnonymousUsage | bool | `true` | Sends anonymous usage data to Traefik Labs |
