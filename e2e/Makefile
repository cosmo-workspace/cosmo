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
# The dashboard and workspaces are served on 127.0.0.1:443 with hosts under
# $(E2E_DOMAIN). The browser in the tests resolves them to 127.0.0.1, so no DNS
# setup is required.

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

ROOT := $(abspath $(CURDIR)/..)
TOOLS_DIR := $(ROOT)/hack/local-run-test
TOOLS_BIN := $(TOOLS_DIR)/bin
BIN := $(CURDIR)/bin
export PATH := $(BIN):$(TOOLS_BIN):$(PATH)
export KUBECONFIG := $(BIN)/kubeconfig
unexport KUBERNETES_SERVICE_PORT
unexport KUBERNETES_SERVICE_HOST
unexport KUBERNETES_PORT

CLUSTER_NAME ?= cosmo-e2e
K3S_VERSION ?= v1.37.2-k3s1
CERT_MANAGER_VERSION ?= v1.21.3
IMAGE_TAG ?= e2e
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

.PHONY: up down test test-installs test-ldap-bind test-ldaps test-ldaps-port test-starttls test-session test-upgrade check cases test-ui
up: cluster ldap images install template ## Create the cluster and install COSMO built from the local source.

down: tools ## Delete the cluster.
	-k3d cluster delete $(CLUSTER_NAME)
	docker volume rm $(DB_VOLUME) >/dev/null 2>&1 || true
	rm -f $(KUBECONFIG)

test: check cosmoctl ## Run the E2E tests.
	npx playwright test $(ARGS)

# Run the tests of tests/install/ for an install: COSMO is reinstalled with the settings, and back.
# $(1): the name of the install (E2E_INSTALL), $(2): the settings for `make install`
define test-install
	$(MAKE) install $(2)
	status=0; E2E_INSTALL=$(1) npx playwright test --project install || status=$$?; \
		$(MAKE) install; exit $$status
endef

test-installs: test-ldap-bind test-ldaps test-ldaps-port test-starttls test-session ## Run all the tests that need another install.

test-ldap-bind: check cosmoctl ## Run the tests of the bind mode of LDAP.
	$(call test-install,ldap-bind,LDAP_MODE=bind)

test-ldaps: check cosmoctl ## Run the tests of LDAPS.
	$(call test-install,ldaps,LDAP_MODE=ldaps)

test-ldaps-port: check cosmoctl ## Run the tests of LDAPS with a port number in the URL.
	$(call test-install,ldaps-port,LDAP_MODE=ldaps-port)

test-starttls: check cosmoctl ## Run the tests of StartTLS of LDAP.
	$(call test-install,starttls,LDAP_MODE=starttls)

test-session: check cosmoctl ## Run the tests of the session lifetime (1 minute).
	$(call test-install,session,SESSION_MAX_MINUTES=1)

test-upgrade: check cosmoctl ## Test the upgrade from the release $(UPGRADE_FROM). The cluster is recreated.
	$(MAKE) down
	$(MAKE) cluster ldap install-release template images
	E2E_INSTALL=upgrade npx playwright test --project upgrade

check: node_modules ## Check the test cases, and the tests against them.
	node hack/testcases.mjs check

cases: node_modules ## Write the test cases with the last results of the tests to reports/testcases.html.
	node hack/testcases.mjs html

test-ui: ## Run the vitest tests of the UI, and keep the results for `make cases`.
	cd $(ROOT)/web/dashboard-ui && yarn vitest --run --reporter=default --reporter=json --outputFile.json=$(CURDIR)/reports/vitest.json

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
	@k3d cluster list $(CLUSTER_NAME) >/dev/null 2>&1 && echo "cluster $(CLUSTER_NAME) already exists" || \
		{ docker volume create --driver local --opt type=tmpfs --opt device=tmpfs --opt o=size=$(DB_SIZE) $(DB_VOLUME) && \
		k3d cluster create $(CLUSTER_NAME) \
			-i rancher/k3s:$(K3S_VERSION) \
			-v "$(DB_VOLUME):/var/lib/rancher/k3s/server/db@server:0" \
			-p "127.0.0.1:80:80@loadbalancer" \
			-p "127.0.0.1:443:443@loadbalancer" \
			--k3s-arg "--disable=traefik@server:*" \
			--kubeconfig-update-default=false \
			--wait; }
	k3d kubeconfig get $(CLUSTER_NAME) > $(KUBECONFIG)
	helm upgrade --install cert-manager cert-manager \
		--repo https://charts.jetstack.io --version $(CERT_MANAGER_VERSION) \
		--namespace cert-manager --create-namespace \
		--set crds.enabled=true --wait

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
	cd $(ROOT) && DOCKER_BUILDKIT=1 docker build . -f dockerfile/controller-manager.Dockerfile -t cosmo-controller-manager:$(IMAGE_TAG)
	cd $(ROOT) && DOCKER_BUILDKIT=1 docker build . -f dockerfile/dashboard.Dockerfile -t cosmo-dashboard:$(IMAGE_TAG)
	./hack/import-images.sh $(CLUSTER_NAME) cosmo-controller-manager:$(IMAGE_TAG) cosmo-dashboard:$(IMAGE_TAG)

install: tools ## Install COSMO with the helm chart.
	helm dependency update $(ROOT)/charts/cosmo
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
		--wait
	# restart to use the new images (same tag)
	kubectl rollout restart deploy -n cosmo-system cosmo-controller-manager cosmo-dashboard
	kubectl rollout status deploy -n cosmo-system cosmo-controller-manager cosmo-dashboard
	# Traefik loads the plugins from the controller-manager only when it starts,
	# so restart it after the controller-manager to use the plugins in the new image
	kubectl rollout restart deploy -n cosmo-system cosmo-traefik
	kubectl rollout status deploy -n cosmo-system cosmo-traefik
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
		--wait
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
	cd $(ROOT) && go build -o $(BIN)/cosmoctl ./cmd/cosmoctl

# The OS libraries for Chromium are installed by `make deps`, not here, because
# it needs sudo and apt. This runs again whenever package.json is changed.
node_modules: package.json package-lock.json
	npm ci
	npx playwright install chromium
	touch node_modules

.PHONY: deps
deps: node_modules ## Install the OS libraries for Chromium (once for each machine, and in CI). Asks for sudo.
	npx playwright install-deps chromium

$(BIN):
	mkdir -p $(BIN)
