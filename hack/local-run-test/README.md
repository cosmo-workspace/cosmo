# Local environment for COSMO development

A k3d cluster with COSMO, cert-manager, Argo CD and OpenLDAP, for developing COSMO.
See the [development guide](../../docs/development/README.md) for the other ways to build and test COSMO,
and [`e2e/`](../../e2e/README.md) for the E2E tests, which use a cluster of their own.

The Makefile downloads k3d, kubectl, helm and the argocd CLI into `bin/` at fixed versions, and uses
`bin/kubeconfig` for the cluster. `make run-local` needs tmux.

## URLs

The environment is made to run in a workspace of COSMO (code-server). The dashboard and the workspaces
in the cluster are served on the hosts under the domain of the workspace, taken from `$VSCODE_PROXY_URI`
(e.g. the dashboard on `https://dash-k3d-<name>.<domain>`). Elsewhere, set `DOMAIN` and `PARENT_URLBASE`.
Either way, `https://*.<domain>` must reach the port 15000 (HTTP) of the cluster with the Host header kept, and you
must set it up yourself. In a workspace, add a route to the port 15000 of the Pod of code-server (COSMO does not make
it: the routes of a workspace match only the hosts of its network rules; the DNS of `*.<domain>` is usually there
already). Elsewhere, resolve `*.<domain>` to the machine and serve it with a proxy. `make show-url` shows the URLs.
Set it up before `make create-all`: `make add-user` logs in to the dashboard on its URL and `make add-workspace` uses
the dashboard, and they stop when they cannot reach it.

## Certificates

When `https://*.<domain>` reaches the port 15443 (HTTPS) of the cluster, for example with the port 443 of the machine
forwarded to it, Traefik serves a certificate for `*.<domain>` from a CA of local-run-test. `make create-all` creates
them with cert-manager (`make deploy-local-ca`). For a cluster created without them, or after `make
uninstall-cosmo-all` (which deletes the namespace `cosmo-system` with the certificate), run `make deploy-local-ca
install-cosmo`. A proxy that ends TLS itself serves its own certificate instead.

The CA is written to `bin/local-run-test-ca.crt`, and `bin/ca-bundle.crt` has it with the CAs of the system.
cosmoctl trusts them with `SSL_CERT_FILE`: the Makefile sets it for cosmoctl without `-k`, `make console` sets it
in the shell when the file is there, and elsewhere run `export SSL_CERT_FILE=<this directory>/bin/ca-bundle.crt`.
The bundle is a copy of the CAs of the system: run `make ca-bundle` again after they are updated. `make console` sets
`SSL_CERT_FILE` when it opens the shell, so open it again after the bundle is made.

To open the dashboard in a browser without a warning, trust the CA in the browser or the OS (optional). Every new
cluster has a new CA, so remove the old one when you delete the cluster, and do not share the key of the CA (the
Secret `local-run-test-ca` in the namespace `cert-manager`): the browser trusts any certificate that it signs.
Copy `bin/local-run-test-ca.crt` to the machine of the browser first.

- macOS (Safari, Chrome): open `local-run-test-ca.crt` in Keychain Access, then open the certificate and set "When
  using this certificate" to "Always Trust".
- Windows (Edge, Chrome): `certutil -user -addstore Root local-run-test-ca.crt`
- Linux (Chrome): `certutil -d sql:$HOME/.pki/nssdb -A -t C,, -n local-run-test-ca -i local-run-test-ca.crt`
  (`certutil` is in `libnss3-tools`)
- Firefox: Settings > Privacy & Security > Certificates > View Certificates > Authorities > Import, and check "Trust
  this CA to identify websites".

## COSMO in the cluster

![overview](assets/test-env-1.dio.svg)

```sh
cd hack/local-run-test
make create-all   # create the cluster, build the images, and install COSMO with templates, users and workspaces
make console      # use the kubeconfig of the cluster and SSL_CERT_FILE (see Certificates) in a new shell
kubectl get po -A
make delete-all   # delete the cluster
```

## COSMO outside the cluster

For repeating changes and tests: the controller-manager, the dashboard and the UI run from the source on the
machine, and the cluster sends the webhooks and the requests to the dashboard to them.

![overview](assets/test-env-2.dio.svg)

```sh
cd hack/local-run-test
make create-all
make run-local    # run the components in a tmux session
make delete-all
```

`make help` lists all the targets.
