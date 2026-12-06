# E2E tests

End-to-end tests of COSMO with [Playwright](https://playwright.dev/).
`make up` creates a k3d cluster for the tests (`cosmo-e2e`), and installs COSMO built from the local source
with an OpenLDAP server. The tests use the dashboard in Chromium, and check the results also in the cluster
and by accessing the workspaces.

See the [development guide](../docs/development/README.md) for the other tests.

The test cases are in [`testcases/`](testcases/). Read [`testcases/common.yaml`](testcases/common.yaml) for the
rules of the tests, the users and the templates of the tests.

## Requirements

- Linux (tested on Ubuntu 24.04) with 4 CPUs and 16 GB of memory, or more.
- Docker with Buildx (`docker buildx bake`), GNU make, Go (the version in [`go.mod`](../go.mod))
  and [Bun](https://bun.sh), which installs the packages of the tests and runs them (the CI uses Bun 1.4.5).
- The ports 80 and 443 of 127.0.0.1 are free. The dashboard and the workspaces are served there,
  on the hosts under `cosmo-e2e.test`. The browser of the tests resolves them to 127.0.0.1, so no DNS setup is needed.
  Another address can be set with `E2E_LB_ADDR` (see [Another cluster](#another-cluster)).

k3d, kubectl and helm are downloaded by the Makefile of [`hack/local-run-test`](../hack/local-run-test), at the versions
`K3D_VERSION`, `KUBECTL_VERSION` and `HELM_VERSION` in it, and checked with their checksums.

The datastore of k3s is kept in memory (a tmpfs Docker volume, `cosmo-e2e-db`, up to 1 GB), because it writes a lot
and the tests time out on a slow disk. It is lost when the machine restarts: run `make down up` then.

## Run the tests

```sh
cd e2e
make deps   # once for each machine: the OS libraries for Chromium (asks for sudo)
make up     # create the cluster and install COSMO (about 5 minutes)
make test   # run the tests (about 7 minutes)
make down   # delete the cluster
```

- Run some of the tests: `make test ARGS="-g NET-"`.
- The tests run in 4 workers. Change it with `E2E_WORKERS=2 make test`.
- After changing the source of COSMO, `make reinstall` rebuilds the images and restarts COSMO. The Go binaries of
  the images are built on this machine, with the build cache of Go.
- `make help` lists all the targets.

### Tests that need another install

Some cases need other settings of COSMO (`install:` in the case). These targets, except `make test-upgrade`,
reinstall COSMO with the settings of each install and run the tests, one install after another, and reinstall it
with the default settings once at the end, also after a failure (`RESTORE=` keeps the last install):

| Target | Install |
|---|---|
| `make test-installs` | all of the below, except the upgrade |
| `make test-ldap-bind` | LDAP in the bind mode |
| `make test-ldaps`, `make test-ldaps-port` | LDAPS, without and with a port number in the URL |
| `make test-starttls` | LDAP with StartTLS |
| `make test-session` | a session lifetime of 1 minute |
| `make test-upgrade` | the release `UPGRADE_FROM` of COSMO, upgraded to the local source |

`make test-upgrade` deletes the cluster and creates it again with the release. Run `make down up` after it
to run the other tests on a clean install.

### Run one at a time

Do not run two runs of the tests at the same time on the cluster: each run deletes the users left by the
previous runs (`global-setup.ts`), and some targets reinstall or restart COSMO.

### Another cluster

A second cluster can run beside `cosmo-e2e`, e.g. for another checkout of the repository, with another name and
another address of the loopback (on Linux, all of 127.0.0.0/8 is the loopback, with no setup):

```sh
make up CLUSTER_NAME=cosmo-e2e2 E2E_LB_ADDR=127.0.0.2
make test
```

Use one checkout for each cluster, and give the name and the address to the first `make up` of the checkout.
`make cluster` (in `make up`) saves them in `bin/cluster.mk` of the checkout, with the kubeconfig, and the other
targets use them. `make` refuses another name or address in that checkout until `make down`. In a checkout without
`bin/cluster.mk`, `make cluster`, `make images` and `make down` (also in `make up`, `make reinstall` and
`make test-upgrade`) refuse to use an existing cluster with the default name, e.g. `cosmo-e2e` of another checkout.
Run `make cluster CLUSTER_NAME=cosmo-e2e` once in the checkout of `cosmo-e2e` if it was created before
`bin/cluster.mk`.

The images built from the source are tagged with the name of the cluster (`e2e` for `cosmo-e2e`), because the
clusters share the Docker of the machine. The image of OpenLDAP keeps one tag (`e2e-openldap:e2e`): do not run
`make up`, `make ldap` or `make test-upgrade` of the two clusters at the same time.

### CI

[`.github/workflows/e2e.yaml`](../.github/workflows/e2e.yaml) runs `make test`, `make test-installs` and
`make test-upgrade` in parallel, each on a cluster of its own, for pull requests and pushes to main.
Run it on another branch by hand from the Actions tab (`workflow_dispatch`).
On pushes to main and by hand, it also runs `make test` on the minimum Kubernetes version of the chart (k3s 1.33).
Run it locally with `make down up K3S_VERSION=v1.33.13-k3s2`, and back to the latest version with `make down up`.
The artifacts of a run:

- `e2e-testcases`: the page of the test cases (see below) with the results of all of them (the E2E tests and the
  vitest tests).
- `e2e-results-<target>`: the results of the tests of the target, uploaded also when the job fails (none when it
  fails before the tests). The job `cases` writes the page of the test cases from them.
- `e2e-report-<target>`, when the job fails: the report, the screenshots and the traces of the failed tests.
- `e2e-dump-<target>`, when the job fails: the state of the cluster, which `make dump` writes to `reports/dump/`
  (the lists of the resources, the events, and the pods and the logs of the components that COSMO does not
  configure; no secrets), and the output of `make up` (`make-up.log`, not for `test-upgrade`). The log of the job
  has the ends of most of these files too (the nodes, the pods, the events, helm and cert-manager), in case the
  upload fails.

On the minimum version, they are `e2e-k8s-min-results-<target>`, `e2e-k8s-min-report-<target>` and
`e2e-k8s-min-dump-<target>`, and the results are not in the page of the test cases.

## Test cases

- `make check` checks the test cases (`testcases/*.yaml`, with [`testcases/schema.json`](testcases/schema.json)),
  and that the tests follow them: each case has a test with the same ID, and the test has the same steps and checks.
- `make cases` writes the test cases to `reports/testcases.html`, with search and filters.
  It shows the last results of the tests too: each run of the tests writes its results to `reports/results/`,
  and `make test-ui` runs the vitest tests of the UI and writes their results to `reports/vitest.json`.
  Open the page in a browser, e.g. with `python3 -m http.server -d reports` and `http://localhost:8000/testcases.html`.

The cases with the status `vitest` are tested by the vitest tests of the UI (`web/dashboard-ui/src/__tests__`),
not by the E2E tests. They run with the other tests of the UI.

## Write a test

1. Write the case in `testcases/<area>.yaml` first: the preconditions, and the steps with the expected results.
   Each expected result is concrete, and says how it is checked: `ui`, `cluster` or `access`.
2. Write the test in `tests/`. Its title starts with the ID of the case. It has a `test.step("1", ...)` for each
   step, and checks each expected result with `check.ui()`, `check.cluster()` or `check.access()` of
   [`lib/check.ts`](lib/check.ts), in the order of the case.
3. Run `make check`, and the test.

- [`fixtures.ts`](fixtures.ts) creates the users (with passwords generated for each run) and the
  workspaces of the tests, and deletes them after the tests. The passwords can be in the reports and the traces
  of Playwright, which is harmless: the users exist only in the cluster of the run.
- [`lib/`](lib/) has the helpers for the dashboard (`ui.ts`), the cluster (`cosmoctl.ts`, `kube.ts`),
  HTTP (`http.ts`) and the LDAP server (`ldap.ts`).
- A test of a known issue of COSMO expects the correct behavior and is marked with `test.fail()`
  (see "Policy" in `testcases/common.yaml`).

## Troubleshooting

- **The cluster does not work after the machine restarted.** The datastore in memory is lost. Run `make down up`.
- **A test times out waiting for a workspace to stop or start.** The machine may be too busy: check
  `/proc/pressure/io` and `docker logs k3d-cosmo-e2e-server-0 | grep "Slow SQL"`. Run the test alone to confirm,
  or use fewer workers (`E2E_WORKERS=2`).
- **`make deps` hangs.** It runs `apt-get` through `bun run playwright install-deps`, which needs the apt mirrors.
- **The browser fails with "Host system is missing dependencies".** Run `make deps`.
- **A failed test.** `test-results/` has the screenshot and the trace of it: `bun run playwright show-trace <trace.zip>`.
- **A job of the CI failed, e.g. `make up` with "context deadline exceeded" of helm.** Read the state of the
  cluster in the artifact `e2e-dump-<target>` (see [CI](#ci)), or at the end of the step "Write the state of the
  cluster" in the log of the job. Locally, `make dump` writes the state to `reports/dump/`. helm waits for the pods
  for `HELM_TIMEOUT` (5 minutes by default), e.g. `make up HELM_TIMEOUT=10m` on a slow machine.
