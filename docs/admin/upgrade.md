# Upgrading COSMO

COSMO is installed with the Helm chart `cosmo/cosmo` (see [GETTING-STARTED.md](../GETTING-STARTED.md)). This page has
the steps to upgrade from 1.0.0-rc8 or later. The steps from older versions are not written here.

To upgrade:

1. Read the release notes of the versions after yours, and the section of your version below. Check that your
   cluster and Helm meet the requirements of the new version first. After `helm repo update cosmo`,
   `helm search repo cosmo/cosmo --devel --versions` lists the versions of the chart.

2. Update the CRDs. `helm upgrade` does not update the CustomResourceDefinitions in the `crds/` directories of a
   chart, neither those of COSMO nor those of the Traefik subchart, so apply them first:

   ```sh
   helm repo update cosmo
   helm show crds cosmo/cosmo --version <version> | kubectl apply --server-side --force-conflicts -f -
   ```

   `--force-conflicts` is needed because Helm created the CRDs and owns their fields. The CRDs of the Traefik chart
   include those of Traefik Hub (`*.hub.traefik.io`), which COSMO does not use.

   If you use your own Traefik (`traefik.enabled: false`), apply only the CRDs of COSMO, so that the CRDs of your
   Traefik are not changed:

   ```sh
   helm pull cosmo/cosmo --version <version> --untar --untardir cosmo-<version>
   kubectl apply --server-side --force-conflicts -f cosmo-<version>/cosmo/crds/
   ```

3. Upgrade the release with your values:

   ```sh
   helm upgrade -n cosmo-system cosmo cosmo/cosmo --version <version> -f values.yaml
   ```

   Use the name and the namespace of your release (`helm list -A`) instead of `cosmo` and `cosmo-system`, here and
   below. `helm get values -n cosmo-system cosmo` shows the values that you gave before.

   Do not use `--reuse-values`. It also keeps the default values of the old chart, including its values for the
   Traefik subchart, which may not be valid for the new chart. Give your values again with `-f` or `--set`, or use
   `--reset-then-reuse-values` (Helm 3.14 or later), which takes the default values of the new chart and keeps only
   the values that you gave.

4. If you use your own Traefik (`traefik.enabled: false`), or the Traefik of the chart as a DaemonSet
   (`traefik.deployment.kind: DaemonSet`), restart it, so that it loads the new version of the plugin cosmo-auth.
   Traefik gets the plugin from the controller-manager only when it starts, so wait for the new controller-manager
   first:

   ```sh
   kubectl -n <namespace> rollout status deploy/cosmo-controller-manager
   kubectl -n <namespace of Traefik> rollout restart deploy/<Deployment of Traefik>   # or ds/<DaemonSet of Traefik>
   ```

   The controller-manager is `cosmo-controller-manager` in the namespace of the release. The Deployment or DaemonSet
   of the Traefik of the chart is `<release name>-traefik` (or the release name, if it has `traefik` in it), unless
   you set `traefik.fullnameOverride` or `traefik.nameOverride`. It is in the namespace set in
   `traefik.namespaceOverride` (`cosmo-system` by default), or in the namespace of the release if that is empty.

   The Traefik of the chart as a Deployment (the default) needs no restart: the controller-manager restarts it when
   the plugin changes, by setting the checksum of the plugin in an annotation of its pods
   (`cosmo-workspace.github.io/traefik-plugins-checksum`). If the controller-manager cannot set it, it logs an error
   whose message ends with `Restart Traefik to load the plugins of this version`: then restart Traefik as above.

   With two or more replicas of the controller-manager, Traefik may restart more than once during the upgrade: if the
   old version also sets the checksum, a pod of the old version may become the leader again and set the checksum of
   the old plugin, which restarts Traefik with the old plugin. Traefik is restarted again with the new plugin when a
   pod of the new version becomes the leader, shortly after the rollout of the controller-manager ends. To check
   it, find `set the checksum of the plugins in the Traefik Deployment, which restarts Traefik` or
   `Traefik has the checksum of the plugins of this version` in the logs of the new controller-manager (only the
   leader logs it, so check each pod), and wait for the rollout of Traefik:

   ```sh
   kubectl -n <namespace of Traefik> rollout status deploy/<Deployment of Traefik>
   ```

If you set `dashboard.session.secretKeys.immutable: true`, the Secret `cosmo-auth-env` is changed only by deleting it
and upgrading again (e.g. to regenerate the keys of the session cookie, or to set `immutable` false). After that,
scale the dashboard to 0 and back:

```sh
kubectl -n cosmo-system scale deploy/cosmo-dashboard --replicas=0
kubectl -n cosmo-system scale deploy/cosmo-dashboard --replicas=<dashboard.replicaCount>
```

A node may give the old values of an immutable Secret to a new pod while another pod uses the Secret. Then the
dashboard uses the old keys and Traefik the new ones, and nobody can sign in.

## From 1.0.0-rc8

### What changes

- Kubernetes 1.33 or later is required. If you use your own Traefik, it must be v3.7.17 or later.
- The new Middleware `cosmo-auth-strip-headers` needs the new version of the plugin cosmo-auth. The Traefik of the
  chart as a Deployment (the default) restarts by itself to load it, once or twice during the upgrade. Restart your
  own Traefik, or the Traefik of the chart as a DaemonSet (step 4 above).
- The Middleware `cosmo-auth` of the chart reads its settings from the Secret `cosmo-auth-env` with
  `urn:k8s:secret:cosmo-auth-env:<KEY>`, and the Traefik of the chart no longer has the Secret as environment
  variables (`envFrom`). A Middleware of your own that uses the plugin with the environment variables of the
  Secret, e.g. `cookieHashKey: "${COOKIE_HASHKEY}"` copied from the old chart, gets empty values, and nobody can sign
  in through it. Change its values to `urn:k8s:secret:cosmo-auth-env:<KEY>` as in the Middleware `cosmo-auth`:

  ```sh
  kubectl -n cosmo-system get middleware cosmo-auth -o yaml
  ```

  Traefik reads the Secret from the namespace of the Middleware, so move the Middleware to the namespace of the
  release if it is in another one. Or give the Secret to Traefik as environment variables again (`traefik.envFrom`
  with a `secretRef` to `cosmo-auth-env`), but Traefik reads them only when it starts: restart it after every change
  of the Secret, e.g. after step 5 below.
- The plugin cosmo-auth no longer expands environment variables inside the values of its settings. A value that is
  a single reference `${NAME}` is still replaced with the environment variable `NAME` of Traefik, and the others are
  used as they are, so that the values can have `$` (e.g. the keys of the session cookie). If a Middleware of your
  own has a reference inside a longer value, e.g. `signInUrl: "https://${HOST}/#/signin"`, change the value to a
  single `${NAME}` or to the value itself.
- The dashboard no longer logs the keys of the session cookie and the password of LDAP search at startup, and the
  chart no longer writes the keys into a comment of the manifest of the release (`helm get manifest`). Someone who
  could read the logs or the release may have them, so regenerate them after the upgrade (step 5 below).
  Regenerating the keys signs out all the users.
- The metrics of the controller-manager:
  - The sidecar kube-rbac-proxy is removed. The controller-manager serves the metrics itself on
    `controllerManager.metrics.port`, now 8443 by default, with HTTPS (a self-signed certificate). It allows only
    requests with a bearer token permitted to get `/metrics`, checked with TokenReview and SubjectAccessReview. A
    malformed or expired token gets 500, not 401.
  - The Service `cosmo-controller-manager-metrics-service` keeps the port 8443 named `https`, so scrapers need no
    change with the default values. Their ServiceAccount needs the ClusterRole `cosmo-metrics-reader`, as before.
  - The values `controllerManager.metrics.kubeRbacProxy.*` are replaced with `controllerManager.metrics.secure`. If
    you set `kubeRbacProxy.enabled: false`, set `secure: false` instead, which serves the metrics with HTTP and no
    authentication. Then the port of the Service is named `http`, not `https`: change the scrapers that select the
    port by its name.
  - The ClusterRole `cosmo-proxy-role` and its binding are renamed to `cosmo-metrics-auth-role` and
    `cosmo-metrics-auth-rolebinding`.
  - The chart fails when the values still have `controllerManager.metrics.kubeRbacProxy`, e.g. in a copy of the old
    `values.yaml`. Such values also have `metrics.port: 8080`, which would move the metrics to the port 8080.
- The ClusterRole of the dashboard no longer has `get`, `list` and `watch` on all the resources (`*`). The dashboard
  links an event to its workspace by reading the object of the event, and it may now get only these objects:
  pods, services, configmaps, serviceaccounts, persistentvolumeclaims and resourcequotas (the core group `""`),
  deployments and replicasets of `apps`, ingressroutes of `traefik.io`, and the resources of COSMO. The events of
  other resources, e.g. of a StatefulSet or a custom resource that your Templates create, are no longer linked to
  their workspaces in the dashboard. Add those resources to `dashboard.additionalEventRegardingRules`, which gives
  the dashboard `get` on them:

  ```yaml
  dashboard:
    additionalEventRegardingRules:
      - apiGroups: [apps]
        resources: [statefulsets]
  ```

- The dashboard no longer has access to the Secrets in the whole cluster. It can get and update only the Secrets
  `password` and `cosmo-user-creds` in the namespace of each user, and create Secrets there: the controller-manager
  binds the new ClusterRole `cosmo-dashboard-user` to the dashboard in the namespace of each user (the RoleBinding
  `cosmo-dashboard`, which it deletes and creates again if it binds another role). The new flags of the
  controller-manager `--dashboard-user-clusterrole`, `--dashboard-serviceaccount` and
  `--dashboard-serviceaccount-namespace` name the ClusterRole and the ServiceAccount to bind, and the chart sets
  them. If you run the controller-manager without the chart, set them: without `--dashboard-user-clusterrole`, it
  creates no RoleBindings, and the users cannot sign in with a password or WebAuthn.
- The new controller-manager creates the RoleBindings of the existing users when it starts. Until then, the users
  cannot sign in with a password or WebAuthn, change their password, or register WebAuthn credentials, and a user
  created with a password in the dashboard is created, but the dashboard cannot show its default password. The
  sign-in with LDAP is not affected. The window is over when the namespace of each user (`cosmo-user-*`) has the
  RoleBinding: `kubectl get rolebinding -A --field-selector metadata.name=cosmo-dashboard`.
- The ClusterRole `cosmo-dashboard` no longer allows any access to Roles and RoleBindings (including `bind`), nor
  the writes on Namespaces, Instances, Templates, ClusterInstances and ClusterTemplates, nor `patch` on Users and
  Workspaces, which the dashboard does not use. A tool of yours that used the ServiceAccount of the dashboard for
  them fails: give it its own ServiceAccount and role.
- The ClusterRoleBinding of the dashboard now binds the ServiceAccount `dashboard.serviceAccount.name`. It bound
  `cosmo-dashboard` whatever the value, so a dashboard with another ServiceAccount had no permissions. If you bound
  a role to that ServiceAccount yourself as a workaround, remove the binding.
- Some values of the chart are fixed:
  - `dashboard.nodeSelector`, `dashboard.tolerations`, `dashboard.affinity` and `dashboard.imagePullSecrets` now
    take effect. The containerPort and the liveness probe of the dashboard follow `dashboard.service.port`, which was
    fixed to 8443.
  - `controllerManager.nameOverride`, `controllerManager.fullnameOverride` and the same values under `dashboard`,
    which had no effect, are removed. The top-level `nameOverride` and `fullnameOverride` are used instead, as
    before. Do not change `nameOverride` of an existing release: it is in the selectors of the Deployments, which
    cannot be changed.
  - Only `debug` and the integer log levels turn on the development mode of the logger (`--zap-devel`). With another
    level, e.g. `error`, the logs are in JSON, not in the console format.
  - `dashboard.inclusterServer.port: 0` now stops the in-cluster server of the dashboard.
  - With `dashboard.tls.enabled: false`, the dashboard now starts. It does not start the in-cluster server, which
    serves its CA certificate to cosmoctl in the workspaces, and logs that cosmoctl in the workspaces cannot log in
    with their service accounts.
  - The unused ConfigMap `cosmo-manager-config` is deleted.
- The Traefik subchart is updated from 28.0.0 to 43.0.0 (Traefik v3.8.0). The values that the old chart gave it do
  not match the schema of the new one, so `helm upgrade --reuse-values` fails with an error like this:

  ```text
  Error: UPGRADE FAILED: values don't meet the specifications of the schema(s) in the following chart(s):
  traefik:
  - at '/ports/websecure': additional properties 'middlewares', 'tls' not allowed
  - at '/service': additional properties 'externalIPs', 'loadBalancerSourceRanges', 'type' not allowed
  ...
  ```

  With your own Traefik (`traefik.enabled: false`), it fails too, in a template of the new chart, because the default
  values of the old chart do not have the new values.

  If you gave your own values to the subchart (under `traefik:`), move them to the keys of the Traefik chart 43.0.0,
  e.g.:
  - `service.type`, `service.externalIPs` and `service.loadBalancerSourceRanges` to `service.spec.*`
  - `ports.web.redirectTo.port: websecure` to `ports.web.http.redirections.entryPoint` (`to: websecure`,
    `scheme: https`)
  - `ports.websecure.tls` and `ports.websecure.middlewares` to `ports.websecure.http.*`
  - `logs.general` to `log`, and `logs.access` to `accessLog`
  - `certResolvers` to `certificatesResolvers`
  - `globalArguments` to `global` or `additionalArguments`
  - `providers.file.content` is now an object, not a string
  - `podSecurityPolicy` is removed

  The default of `additionalArguments` now has `--serversTransport.insecureSkipVerify=true`, which was in
  `globalArguments`. If you set `additionalArguments`, keep `--serversTransport.insecureSkipVerify=true` and add
  yours after it. Helm replaces a list, and without it Traefik does not accept the self-signed certificates of COSMO.

  The plugin cosmo-auth is now loaded with `experimental.localPlugins` of the Traefik chart, which adds the argument
  and the volume mount of the plugin. If your values still have the old items for the plugin, remove them:
  `--experimental.localPlugins.cosmoauth.modulename=github.com/cosmo-workspace/cosmoauth` in `additionalArguments`,
  and the mount of `local-plugins` at `/plugins-local` in `additionalVolumeMounts`. Traefik still loads the plugin
  with them, but they are no longer needed. If you set `deployment.initContainers` or `deployment.additionalVolumes`,
  keep the items of the new `values.yaml` in them: the init container `copy-plugins` puts the plugin in the volume
  `local-plugins`.

  The chart no longer gives Traefik the volume `plugins` at `/plugins-storage`, which cosmo-auth does not use. If your
  values still have it, remove the mount of `plugins` at `/plugins-storage` from `additionalVolumeMounts` and the
  volume `plugins` from `deployment.additionalVolumes`. A mount without the volume makes Kubernetes reject the
  Deployment of Traefik, and a volume without the mount leaves nowhere to download the plugins of the catalog
  (`experimental.plugins`). With `experimental.plugins`, the Traefik chart adds the volume and its mount by itself.

  Some defaults of the Traefik chart also change, e.g. the IngressRoute of the dashboard of Traefik is not created
  (`ingressRoute.dashboard.enabled: false`), and the entrypoint `traefik` is on the port 8080, not 9000. See the
  values and the release notes of the Traefik chart (https://github.com/traefik/traefik-helm-chart/releases) for the
  others. `traefik.enabled` and `traefik.namespaceOverride` do not change.
- The Traefik of the chart now serves only the routes of COSMO, so that it and another Traefik in the cluster, e.g. the
  Traefik of k3s, do not serve the routes of each other (see [traefik.md](traefik.md)). It no longer creates its
  IngressClass (`cosmo-traefik` for the release `cosmo`), which was the default IngressClass of the cluster, and no
  longer serves Ingresses. It serves only the IngressRoutes of the class `cosmo-traefik`
  (`traefik.providers.kubernetesCRD.ingressClass`): with `spec.ingressClassName: cosmo-traefik`, or without it, with
  the annotation `kubernetes.io/ingress.class: cosmo-traefik`. The chart and the controller-manager set both on the
  IngressRoutes of the dashboard and the workspaces. With your own Traefik (`traefik.enabled: false`), nothing
  changes: no class is set.

  If other applications use the Traefik of the chart, change them:
  - Set the class in their IngressRoutes, including your own IngressRoutes with the Middleware `cosmo-auth`. Without
    it, they get 404 after the upgrade:

    ```yaml
    spec:
      ingressClassName: cosmo-traefik
    ```

    The annotation works too, but Traefik v3.7 and later log a warning that it is deprecated.
  - The IngressRoutes of the Traefik chart (`traefik.ingressRoute.dashboard`, `traefik.ingressRoute.healthcheck`) get
    no class, because the Traefik chart sets it only with its IngressClass. If you enabled them, add the annotation
    in `traefik.ingressRoute.<name>.annotations` (Traefik logs the warning for it), or disable them and create the
    IngressRoutes in `traefik.extraObjects` with `spec.ingressClassName`. Set the class also in the other
    IngressRoutes of `traefik.extraObjects`.
  - Their Ingresses are no longer served, including those that got the IngressClass of the chart as the default
    class when they were created without a class. Move them to another ingress controller, or serve them again with
    `traefik.ingressClass.enabled: true` and `traefik.providers.kubernetesIngress.enabled: true`. The Traefik of the
    chart then also serves the Ingresses without a class and those of any IngressClass of Traefik, so do this only if
    no other Traefik is in the cluster.
  - A new Ingress without a class no longer gets the IngressClass of the chart. It gets the default IngressClass of
    the cluster, if there is one.

  During the upgrade, the URLs of the workspaces may get 404 for a short time: the new Traefik serves the
  IngressRoute of a workspace after the new controller-manager has set its class.

### Steps

1. Check that the cluster is Kubernetes 1.33 or later (`kubectl version`), and, for the second way below, that Helm
   is 3.14 or later (`helm version`). If you use your own Traefik, upgrade it to v3.7.17 or later first (the chart
   uses v3.8): the new Middleware `cosmo-auth` reads its settings from the Secret `cosmo-auth-env` with
   `urn:k8s:secret:`, and older versions show the values of the Secret in the API and the dashboard of Traefik.

2. Apply the CRDs of the new version, as in step 2 above.

3. Upgrade in one of these ways:

   - With your values file. If it is a copy of the old `values.yaml`, start from the `values.yaml` of the new chart
     instead (`helm show values cosmo/cosmo --version <version> > values-new.yaml`), copy only your changes into it,
     and use it as your `values.yaml`: the old one has values for the Traefik subchart that the new one rejects.
     Otherwise, remove `controllerManager.metrics.kubeRbacProxy` and `controllerManager.metrics.port` from it, if it
     has them.

     In both cases:
     - Move your values under `traefik:` to the keys of the Traefik chart 43.0.0, as above.
     - If you set `traefik.additionalArguments`, keep `--serversTransport.insecureSkipVerify=true` in it.
     - Remove the old items for the plugin from `traefik.additionalArguments` and `traefik.additionalVolumeMounts`,
       if you set them (see above).
     - Remove the volume `plugins` from `traefik.deployment.additionalVolumes` and its mount at `/plugins-storage`
       from `traefik.additionalVolumeMounts`, if you set them (see above).
     - If you had set `kubeRbacProxy.enabled: false`, set `controllerManager.metrics.secure: false`.
     - If you had changed `kubeRbacProxy.port`, set `controllerManager.metrics.port` to it.

     Then:

     ```sh
     helm upgrade -n cosmo-system cosmo cosmo/cosmo --version <version> -f values.yaml
     ```

   - With the values that you gave before (e.g. with `--set`), if none of them is under `traefik:`, other than
     `traefik.enabled` and `traefik.namespaceOverride`:

     ```sh
     helm upgrade -n cosmo-system cosmo cosmo/cosmo --version <version> --reset-then-reuse-values \
       --set controllerManager.metrics.kubeRbacProxy=false --set controllerManager.metrics.port=8443
     ```

     The two `--set` replace the old values of the metrics, and are needed only if you gave any. Add
     `--set controllerManager.metrics.secure=false` if you had set `kubeRbacProxy.enabled=false`. If you had changed
     `kubeRbacProxy.port`, give it to `controllerManager.metrics.port` instead of 8443. Helm may print a warning
     `cannot overwrite table with non table for controllerManager.metrics.kubeRbacProxy (...)`, which is expected.

4. If you use your own Traefik, or the Traefik of the chart as a DaemonSet, restart it, as in step 4 above.

5. Regenerate the keys of the session cookie, and change the password of LDAP search if you set it:

   - If the chart generated the keys (`dashboard.session.secretKeys` not set), delete the Secret and upgrade again
     with the same version and values as in step 3. The chart generates new keys, and the dashboard restarts. Run
     the two commands one after the other: the dashboard and Traefik cannot read the Secret between them.

     ```sh
     kubectl -n cosmo-system delete secret cosmo-auth-env
     helm upgrade -n cosmo-system cosmo cosmo/cosmo --version <version> -f values.yaml
     ```

     If you upgraded with `--reset-then-reuse-values` in step 3, use it here instead of `-f values.yaml`, without
     the `--set`.

   - If you set the keys in `dashboard.session.secretKeys` (e.g. with Argo CD), set new random values of 64
     characters for `COOKIE_HASHKEY` and 32 characters for `COOKIE_BLOCKKEY`, base64 encoded, e.g.

     ```sh
     openssl rand -base64 48 | tr -d '\n' | base64 | tr -d '\n'   # COOKIE_HASHKEY
     openssl rand -base64 24 | tr -d '\n' | base64 | tr -d '\n'   # COOKIE_BLOCKKEY
     ```

     and upgrade (or sync, with Argo CD). If `secretKeys.immutable` is true, delete the Secret before the upgrade.

   - If `secretKeys.immutable` is true, scale the dashboard to 0 and back after the upgrade (see above).

   - For the password of LDAP search, change it in the LDAP server, set the new one in
     `dashboard.auth.ldap.searchBindPassword`, and upgrade.
