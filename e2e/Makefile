# E2E tests for COSMO.
#
# This creates a dedicated k3d cluster for E2E tests, installs COSMO built
# from the local source with an OpenLDAP server, and runs Playwright tests
# against the dashboard. The test cases are in testcases/*.yaml (`make cases` shows them).
#
#   make deps  # install the OS libraries for Chromium (once for each machine, needs sudo)
#   make up    # create the cluster and install COSMO (about 5 minutes)
#   make test  # run the E2E tests (ARGS="-g NET-" to run some of them)
#   make down  # delete the cluster
#
# The dashboard and workspaces are served on $(E2E_LB_ADDR):443 (127.0.0.1 by
# default) with hosts under $(E2E_DOMAIN). The browser in the tests resolves them
# to $(E2E_LB_ADDR), so no DNS setup is required.
#
# Another cluster can run beside it, from another checkout, with another name and
# another loopback address, e.g. `make up CLUSTER_NAME=cosmo-e2e2 E2E_LB_ADDR=127.0.0.2`.
# The checkout keeps them for the other targets (bin/cluster.mk) until `make down`.

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

ROOT := $(abspath $(CURDIR)/..)
TOOLS_DIR := $(ROOT)/hack/local-run-test
TOOLS_BIN := $(TOOLS_DIR)/bin
BIN := $(CURDIR)/bin
export PATH := $(BIN):$(TOOLS_BIN):$(PATH)
export KUBECONFIG := $(BIN)/kubeconfig
# The timeout of `helm --wait`, the default of helm. When it ends, helm fails with "context deadline exceeded",
# and `make dump` shows the pods which were not ready.
HELM_TIMEOUT ?= 5m
unexport KUBERNETES_SERVICE_PORT
unexport KUBERNETES_SERVICE_HOST
unexport KUBERNETES_PORT

# The cluster of this checkout, and the address of its loadbalancer (the ports 80 and 443) for the tests.
# `make cluster` saves them in $(BIN)/cluster.mk, so that the other targets use the same cluster without them.
-include $(BIN)/cluster.mk
CLUSTER_NAME ?= $(or $(SAVED_CLUSTER_NAME),cosmo-e2e)
override E2E_LB_ADDR := $(or $(E2E_LB_ADDR),$(SAVED_E2E_LB_ADDR),127.0.0.1)
export E2E_LB_ADDR
ifneq ($(SAVED_CLUSTER_NAME),)
ifneq ($(CLUSTER_NAME)/$(E2E_LB_ADDR),$(SAVED_CLUSTER_NAME)/$(SAVED_E2E_LB_ADDR))
$(error This checkout is for the cluster $(SAVED_CLUSTER_NAME) on $(SAVED_E2E_LB_ADDR) ($(BIN)/cluster.mk), \
	not $(CLUSTER_NAME) on $(E2E_LB_ADDR). Run `make down` for it first, or use another checkout)
endif
endif
# An existing cluster that this checkout has not saved in $(BIN)/cluster.mk may be the cluster of another checkout:
# `make cluster`, `make images` and `make down` use it only when its name is given (on the command line or in the
# environment), not with the default name.
define check-own-cluster
@if [ ! -f $(BIN)/cluster.mk ] && [ "$(origin CLUSTER_NAME)" = file ] && k3d cluster list $(CLUSTER_NAME) >/dev/null 2>&1; then \
	echo "The cluster $(CLUSTER_NAME) exists, and this checkout has no $(BIN)/cluster.mk: it may be the cluster of" \
		"another checkout. To use it from this checkout, run \`make cluster CLUSTER_NAME=$(CLUSTER_NAME)" \
		"E2E_LB_ADDR=<its address>\` once. To create another cluster, give another CLUSTER_NAME and E2E_LB_ADDR." >&2; \
	exit 1; \
fi
endef
K3S_VERSION ?= v1.37.2-k3s1
CERT_MANAGER_VERSION ?= v1.21.3
# The tag of the images built from the local source. They are built in the Docker of the machine, which the clusters
# share, so another cluster has its own tag: a build for one does not replace the images being imported to the other.
IMAGE_TAG ?= $(if $(filter cosmo-e2e,$(CLUSTER_NAME)),e2e,$(CLUSTER_NAME))
# the OpenLDAP server (hack/openldap, manifests/openldap.yaml)
LDAP_IMAGE := e2e-openldap:e2e

# The datastore of k3s is kept in memory (tmpfs), because it writes a lot and the tests time out on a slow disk.
# It is lost when the machine restarts: run `make down up` then.
DB_VOLUME := $(CLUSTER_NAME)-db
DB_SIZE ?= 1g

# hosts: dashboard.$(E2E_DOMAIN), {{NETRULE}}-{{WORKSPACE}}-{{USER}}.$(E2E_DOMAIN)
# (not DOMAIN, which is set for hack/local-run-test in the login shell of cosmo-dev)
export E2E_DOMAIN ?= cosmo-e2e.test
export E2E_DASHBOARD_URL ?= https://dashboard.$(E2E_DOMAIN)

# the chart version of the release to upgrade from (`make test-upgrade`)
UPGRADE_FROM ?= 1.0.0-rc8

# The settings of COSMO for the tests that need another install (tests/install/).
# LDAP_MODE: search (default), bind, ldaps, ldaps-port or starttls
LDAP_MODE ?= search
# the session lifetime of the dashboard (default: the chart default)
SESSION_MAX_MINUTES ?=

LDAP_URL := --set dashboard.auth.ldap.url=ldap://openldap.e2e-ldap.svc.cluster.local:1389
# The URLs with TLS use the default ports (636, 389) of the service, except for LDAP-12 (ldaps-port)
LDAPS_URL := --set dashboard.auth.ldap.url=ldaps://openldap.e2e-ldap.svc.cluster.local
LDAPS_PORT_URL := --set dashboard.auth.ldap.url=ldaps://openldap.e2e-ldap.svc.cluster.local:1636
STARTTLS_URL := --set dashboard.auth.ldap.url=ldap://openldap.e2e-ldap.svc.cluster.local
LDAP_CA := --set dashboard.auth.ldap.tls.secretName=openldap-ca
LDAP_SETTINGS = $(if $(filter bind,$(LDAP_MODE)),$(LDAP_URL) $(LDAP_BIND_MODE),\
	$(if $(filter ldaps,$(LDAP_MODE)),$(LDAPS_URL) $(LDAP_CA) $(LDAP_SEARCH_MODE),\
	$(if $(filter ldaps-port,$(LDAP_MODE)),$(LDAPS_PORT_URL) $(LDAP_CA) $(LDAP_SEARCH_MODE),\
	$(if $(filter starttls,$(LDAP_MODE)),$(STARTTLS_URL) $(LDAP_CA) --set dashboard.auth.ldap.tls.startTls=true $(LDAP_SEARCH_MODE),\
	$(LDAP_URL) $(LDAP_SEARCH_MODE)))))
LDAP_SEARCH_MODE := \
	--set 'dashboard.auth.ldap.searchBindDN=cn=admin\,dc=cosmo-e2e\,dc=test' \
	--set-file dashboard.auth.ldap.searchBindPassword=<(kubectl get secret -n e2e-ldap openldap-admin -o jsonpath='{.data.password}' | base64 -d) \
	--set 'dashboard.auth.ldap.searchBaseDN=ou=users\,dc=cosmo-e2e\,dc=test' \
	--set 'dashboard.auth.ldap.searchFilter=(uid=%s)'
LDAP_BIND_MODE := \
	--set 'dashboard.auth.ldap.bindDn=uid=%s\,ou=users\,dc=cosmo-e2e\,dc=test'

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: up down test test-installs test-ldap-bind test-ldaps test-ldaps-port test-starttls test-session test-upgrade check cases dump test-ui
up: cluster ldap images install template ## Create the cluster and install COSMO built from the local source.

down: tools ## Delete the cluster.
	$(check-own-cluster)
	-k3d cluster delete $(CLUSTER_NAME)
	docker volume rm $(DB_VOLUME) >/dev/null 2>&1 || true
	rm -f $(KUBECONFIG) $(BIN)/cluster.mk

test: check cosmoctl ## Run the E2E tests.
	bun run playwright test $(ARGS)

# The installs for the tests of tests/install/ (E2E_INSTALL), and their settings for `make install`
INSTALLS := ldap-bind ldaps ldaps-port starttls session
INSTALL_SETTINGS_ldap-bind := LDAP_MODE=bind
INSTALL_SETTINGS_ldaps := LDAP_MODE=ldaps
INSTALL_SETTINGS_ldaps-port := LDAP_MODE=ldaps-port
INSTALL_SETTINGS_starttls := LDAP_MODE=starttls
INSTALL_SETTINGS_session := SESSION_MAX_MINUTES=1

# After the tests of tests/install/, COSMO is installed with the default settings again, also after a failure,
# so that `make test` can run next. RESTORE= keeps the last install (in CI, where the cluster is not used again).
RESTORE ?= 1

# Run the tests of tests/install/ for the installs $(1), one after another: COSMO is reinstalled with the settings
# of each, and with the default settings once at the end. The other installs run after a failed one.
define test-install
	status=0; \
	$(foreach i,$(1),{ $(MAKE) install $(INSTALL_SETTINGS_$(i)) && E2E_INSTALL=$(i) bun run playwright test --project install; } || status=1; ) \
	$(if $(RESTORE),$(MAKE) install || status=1;) \
	exit $$status
endef

test-installs: check cosmoctl ## Run all the tests that need another install.
	$(call test-install,$(INSTALLS))

test-ldap-bind: check cosmoctl ## Run the tests of the bind mode of LDAP.
	$(call test-install,ldap-bind)

test-ldaps: check cosmoctl ## Run the tests of LDAPS.
	$(call test-install,ldaps)

test-ldaps-port: check cosmoctl ## Run the tests of LDAPS with a port number in the URL.
	$(call test-install,ldaps-port)

test-starttls: check cosmoctl ## Run the tests of StartTLS of LDAP.
	$(call test-install,starttls)

test-session: check cosmoctl ## Run the tests of the session lifetime (1 minute).
	$(call test-install,session)

test-upgrade: check cosmoctl ## Test the upgrade from the release $(UPGRADE_FROM). The cluster is recreated.
	$(MAKE) down
	# the same cluster again: down removes $(BIN)/cluster.mk
	$(MAKE) cluster ldap install-release template images CLUSTER_NAME=$(CLUSTER_NAME) E2E_LB_ADDR=$(E2E_LB_ADDR)
	E2E_INSTALL=upgrade bun run playwright test --project upgrade

check: node_modules ## Check the test cases, and the tests against them.
	bun hack/testcases.mjs check

cases: node_modules ## Write the test cases with the last results of the tests to reports/testcases.html.
	bun hack/testcases.mjs html

# The lines of each file which `make dump` writes to its output
DUMP_LINES ?= 300
dump: tools ## Write the state of the cluster to reports/dump/, for a failed job of the CI. No secrets.
	mkdir -p reports/dump
	@# only the lists and the events: the pods of COSMO have the settings in their args, and their logs too
	-k3d cluster list > reports/dump/k3d.txt 2>&1
	-kubectl get nodes -o wide > reports/dump/nodes.txt 2>&1
	-kubectl get pods -A -o wide > reports/dump/pods.txt 2>&1
	-kubectl get pods,deployments,replicasets,jobs,services -A -o wide > reports/dump/resources.txt 2>&1
	-kubectl get certificates,issuers,clusterissuers -A > reports/dump/certificates.txt 2>&1
	-kubectl get events -A --sort-by=.lastTimestamp > reports/dump/events.txt 2>&1
	-helm list -A -a > reports/dump/helm.txt 2>&1
	@# the pods of the components which COSMO does not configure
	-kubectl describe pods -n cert-manager > reports/dump/describe-cert-manager.txt 2>&1
	-kubectl describe pods -n kube-system > reports/dump/describe-kube-system.txt 2>&1
	-kubectl logs -n cert-manager --all-containers --prefix --tail=200 --ignore-errors \
		-l app.kubernetes.io/instance=cert-manager > reports/dump/logs-cert-manager.txt 2>&1
	@# A short state in the output too (in the CI, the log of the job), as the files may be lost when their upload
	@# fails. The ends of the files: the events are sorted by time, the last ones are the newest.
	-@for f in k3d nodes pods events helm describe-cert-manager logs-cert-manager; do \
		echo "===== reports/dump/$$f.txt (the last $(DUMP_LINES) lines)"; \
		tail -n $(DUMP_LINES) reports/dump/$$f.txt || true; \
	done

test-ui: ## Run the vitest tests of the UI, and keep the results for `make cases`.
	cd $(ROOT)/web/dashboard-ui && bun run vitest --run --reporter=default --reporter=json --outputFile.json=$(CURDIR)/reports/vitest.json

##---------------------------------------------------------------------
##@ Cluster
##---------------------------------------------------------------------
.PHONY: cluster pull-images ldap images install install-release template reinstall

# k3d pulls the images which are not there, without retrying on a network error. CI pulls them first with this target.
PULL_RETRIES ?= 5
pull-images: tools ## Pull the images of k3s and k3d for the cluster, retrying on errors.
	@k3d_version=$$(k3d version | awk '$$1 == "k3d" {sub(/^v/, "", $$3); print $$3}'); \
	[ -n "$$k3d_version" ] || { echo "cannot get the version of k3d"; exit 1; }; \
	for image in rancher/k3s:$(K3S_VERSION) ghcr.io/k3d-io/k3d-proxy:$$k3d_version ghcr.io/k3d-io/k3d-tools:$$k3d_version; do \
		for i in $$(seq $(PULL_RETRIES)); do \
			docker pull -q $$image && break; \
			[ $$i -lt $(PULL_RETRIES) ] || exit 1; \
			echo "failed to pull $$image, retrying"; sleep 10; \
		done; \
	done

cluster: tools $(BIN) ## Create the k3d cluster and deploy cert-manager.
	$(check-own-cluster)
	@k3d cluster list $(CLUSTER_NAME) >/dev/null 2>&1 && echo "cluster $(CLUSTER_NAME) already exists" || \
		{ docker volume create --driver local --opt type=tmpfs --opt device=tmpfs --opt o=size=$(DB_SIZE) $(DB_VOLUME) && \
		k3d cluster create $(CLUSTER_NAME) \
			-i rancher/k3s:$(K3S_VERSION) \
			-v "$(DB_VOLUME):/var/lib/rancher/k3s/server/db@server:0" \
			-p "$(E2E_LB_ADDR):80:80@loadbalancer" \
			-p "$(E2E_LB_ADDR):443:443@loadbalancer" \
			--k3s-arg "--disable=traefik@server:*" \
			--kubeconfig-update-default=false \
			--wait; }
	k3d kubeconfig get $(CLUSTER_NAME) > $(KUBECONFIG)
	printf 'SAVED_CLUSTER_NAME := %s\nSAVED_E2E_LB_ADDR := %s\n' $(CLUSTER_NAME) $(E2E_LB_ADDR) > $(BIN)/cluster.mk
	helm upgrade --install cert-manager cert-manager \
		--repo https://charts.jetstack.io --version $(CERT_MANAGER_VERSION) \
		--namespace cert-manager --create-namespace \
		--set crds.enabled=true --wait --timeout $(HELM_TIMEOUT)

ldap: tools ## Deploy an OpenLDAP server for the tests of LDAP authentication.
	kubectl create namespace e2e-ldap --dry-run=client -o yaml | kubectl apply -f -
	# the admin password is generated, and kept only in the Secret
	kubectl get secret -n e2e-ldap openldap-admin >/dev/null 2>&1 || \
		openssl rand -hex 24 | tr -d '\n' | \
		kubectl create secret generic -n e2e-ldap openldap-admin --from-file=password=/dev/stdin
	kubectl apply -f manifests/openldap-cert.yaml
	kubectl wait -n e2e-ldap certificate/openldap-tls --for=condition=Ready --timeout=120s
	DOCKER_BUILDKIT=1 docker build $(ROOT)/hack/openldap -t $(LDAP_IMAGE)
	./hack/import-images.sh $(CLUSTER_NAME) $(LDAP_IMAGE)
	kubectl apply -f manifests/openldap.yaml
	kubectl rollout status deploy -n e2e-ldap openldap --timeout=180s
	# the CA certificate for the dashboard (dashboard.auth.ldap.tls.secretName)
	kubectl create namespace cosmo-system --dry-run=client -o yaml | kubectl apply -f -
	kubectl create secret generic -n cosmo-system openldap-ca \
		--from-file=ca.crt=<(kubectl get secret -n e2e-ldap openldap-tls -o jsonpath='{.data.ca\.crt}' | base64 -d) \
		--dry-run=client -o yaml | kubectl apply -f -

images: tools ## Build the images from the local source and import them to the cluster.
	$(check-own-cluster)
	# The binaries are built here, with the build cache of Go, and docker-bake.hcl puts them in the images in place
	# of the stages "builder" of the Dockerfiles, which build them without a cache.
	$(MAKE) -C $(ROOT) embed-traefik-plugins
	cd $(ROOT) && CGO_ENABLED=0 GOOS=linux go build -o $(BIN)/images/controller-manager/workspace/manager ./cmd/controller-manager
	cd $(ROOT) && CGO_ENABLED=0 GOOS=linux go build -o $(BIN)/images/dashboard/cosmo/dashboard ./cmd/dashboard
	# COPY keeps the mode (0700 with umask 077), and the user of the images is not root
	chmod 755 $(BIN)/images/controller-manager/workspace/manager $(BIN)/images/dashboard/cosmo/dashboard
	# the two images at the same time
	cd $(ROOT) && IMAGE_TAG=$(IMAGE_TAG) docker buildx bake -f e2e/docker-bake.hcl --load
	# `make install` restarts COSMO to use the new images (also after a failed import of a part of them).
	# Not for `make -j`: install must run after images.
	touch $(BIN)/images-imported
	./hack/import-images.sh $(CLUSTER_NAME) cosmo-controller-manager:$(IMAGE_TAG) cosmo-dashboard:$(IMAGE_TAG)

install: tools ## Install COSMO with the helm chart.
	helm dependency update $(ROOT)/charts/cosmo
	# the images are new to a running COSMO when they are imported after the last install
	@if [[ -f $(BIN)/images-imported ]] && helm status cosmo -n cosmo-system >/dev/null 2>&1; then \
		touch $(BIN)/images-restart; fi
	helm upgrade --install cosmo $(ROOT)/charts/cosmo \
		--namespace cosmo-system --create-namespace \
		--set domain=$(E2E_DOMAIN) \
		--set controllerManager.image.repository=cosmo-controller-manager \
		--set controllerManager.image.tag=$(IMAGE_TAG) \
		--set controllerManager.image.pullPolicy=Never \
		--set dashboard.image.repository=cosmo-dashboard \
		--set dashboard.image.tag=$(IMAGE_TAG) \
		--set dashboard.image.pullPolicy=Never \
		--set dashboard.ingressRoute.host=dashboard \
		--set dashboard.auth.ldap.enabled=true \
		$(LDAP_SETTINGS) \
		$(if $(SESSION_MAX_MINUTES),--set dashboard.session.maxMinutes=$(SESSION_MAX_MINUTES)) \
		--wait --timeout $(HELM_TIMEOUT)
	# Restart COSMO to use the new images (same tag), only when they are new to it: a change of the settings
	# restarts the pods that use them by itself (the settings of the installs are all in the pod of the dashboard;
	# a setting which Traefik reads only when it starts would need a restart of Traefik). Traefik loads the plugins
	# from the controller-manager only when it starts, so restart it after the controller-manager to use the plugins
	# in the new image.
	if [[ -f $(BIN)/images-restart ]]; then \
		kubectl rollout restart deploy -n cosmo-system cosmo-controller-manager cosmo-dashboard && \
		kubectl rollout status deploy -n cosmo-system cosmo-controller-manager cosmo-dashboard && \
		kubectl rollout restart deploy -n cosmo-system cosmo-traefik; fi
	kubectl rollout status deploy -n cosmo-system cosmo-controller-manager cosmo-dashboard cosmo-traefik
	rm -f $(BIN)/images-imported $(BIN)/images-restart
	./hack/wait-leader.sh

install-release: tools ## Install the release $(UPGRADE_FROM) of COSMO, for the upgrade tests.
	helm upgrade --install cosmo cosmo \
		--repo https://cosmo-workspace.github.io/charts --version $(UPGRADE_FROM) \
		--namespace cosmo-system --create-namespace \
		--set domain=$(E2E_DOMAIN) \
		--set dashboard.ingressRoute.host=dashboard \
		--set controllerManager.metrics.kubeRbacProxy.image.repository=quay.io/brancz/kube-rbac-proxy \
		--set dashboard.auth.ldap.enabled=true \
		$(LDAP_URL) $(LDAP_SEARCH_MODE) \
		--wait --timeout $(HELM_TIMEOUT)
	./hack/wait-leader.sh

template: tools ## Apply the templates for E2E tests.
	until kubectl apply -f manifests/templates/; do sleep 2; done
	# a real workspace (WS-18)
	kubectl apply -f $(ROOT)/example/workspaces/code-server.yaml

reinstall: images install ## Rebuild the images and restart COSMO after changing the source.

##---------------------------------------------------------------------
##@ Tools
##---------------------------------------------------------------------
.PHONY: tools cosmoctl

tools: ## Download k3d, kubectl and helm (shared with hack/local-run-test).
	$(MAKE) -C $(TOOLS_DIR) k3d kubectl helm

cosmoctl: $(BIN) ## Build cosmoctl from the local source.
	cd $(ROOT) && CGO_ENABLED=0 go build -o $(BIN)/cosmoctl ./cmd/cosmoctl

# The OS libraries for Chromium are installed by `make deps`, not here, because
# it needs sudo and apt. This runs again whenever package.json is changed.
node_modules: package.json bun.lock
	bun install --frozen-lockfile
	bun run playwright install chromium
	touch node_modules

.PHONY: deps
deps: node_modules ## Install the OS libraries for Chromium (once for each machine, and in CI). Asks for sudo.
	bun run playwright install-deps chromium

$(BIN):
	mkdir -p $(BIN)
