
# Image URL to use all building/pushing image targets
VERSION ?=
PRERELEASE ?= false
QUICK_BUILD ?= no

MANAGER_VERSION   ?= $(VERSION)
DASHBOARD_VERSION ?= $(VERSION)
COSMOCTL_VERSION  ?= $(VERSION)

CHART_VERSION   ?= $(VERSION)

IMG_MANAGER ?= cosmo-controller-manager:$(MANAGER_VERSION)
IMG_DASHBOARD ?= cosmo-dashboard:$(DASHBOARD_VERSION)
# Options of controller-gen for the CRDs (apiextensions.k8s.io/v1). generateEmbeddedObjectMeta generates the schema
# of the metadata (name, labels, annotations, ...) of the embedded objects, so that it is not pruned.
CRD_OPTIONS ?= "crd:generateEmbeddedObjectMeta=true"

# Setting SHELL to bash allows bash commands to be executed by recipes.
# This is a requirement for 'setup-envtest.sh' in the test target.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

##---------------------------------------------------------------------
##@ General
##---------------------------------------------------------------------

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk commands is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

.PHONY: all
all: manager cosmoctl dashboard

##---------------------------------------------------------------------
##@ Development
##---------------------------------------------------------------------

.PHONY: manifests
manifests: controller-gen ## Generate WebhookConfiguration and CustomResourceDefinition objects.
ifeq ($(QUICK_BUILD),no)
	$(CONTROLLER_GEN) $(CRD_OPTIONS) webhook paths="./api/..." output:crd:artifacts:config=config/crd/bases
	$(CONTROLLER_GEN) $(CRD_OPTIONS) webhook paths="./internal/webhooks" output:crd:artifacts:config=config/crd/bases
endif

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
ifeq ($(QUICK_BUILD),no)
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./api/..."
	$(CONTROLLER_GEN) object paths="./third_party/..."
endif

.PHONY: proto-generate 
proto-generate:  ## Generate code protocol buffer api.
	make -C proto/ all

.PHONY: chart-manifests
chart-manifests: manifests ## Copy the generated CRDs, the webhook manifests and the default UserAddon into the chart.
ifeq ($(QUICK_BUILD),no)
	$(MAKE) -C charts
endif

# helm-docs writes the table of the values into the README of the chart, from the comments in values.yaml.
# gen-cosmoctl-docs fails on the files of removed commands, to be removed by hand.
.PHONY: docs
docs: go helm-docs crd-ref-docs ## Generate the reference documentation (docs/reference and the README of the chart).
ifeq ($(QUICK_BUILD),no)
	@# helm-docs exits with 0 even when it skips the chart (e.g. a broken values.yaml) or cannot write the README
	@# (e.g. a broken README.md.gotmpl), and only logs it. The whole output is taken first and then checked.
	@status=0; out=$$($(HELM_DOCS) --chart-search-root charts --chart-to-generate charts/cosmo \
		--template-files README.md.gotmpl --sort-values-order file 2>&1) || status=$$?; echo "$$out"; [ $$status -eq 0 ] && \
		grep -q 'Generating README Documentation for chart charts/cosmo' <<<"$$out" && \
		! grep -qE 'level=(warning|error|fatal)' <<<"$$out"
	@# the links to the Kubernetes API reference follow the version of k8s.io/api in go.mod
	@v=1.$$($(GO) list -m -f '{{.Version}}' k8s.io/api | cut -d. -f2); \
		grep -q "kubernetesVersion: \"$$v\"" hack/crd-ref-docs/config.yaml || \
		{ echo "Set kubernetesVersion: \"$$v\" in hack/crd-ref-docs/config.yaml (the version of k8s.io/api)"; exit 1; }
	mkdir -p docs/reference
	$(CRD_REF_DOCS) --source-path ./api/v1alpha1 --config hack/crd-ref-docs/config.yaml --renderer markdown \
		--output-path docs/reference/crds.md
	$(GO) run ./hack/gen-cosmoctl-docs docs/reference/cosmoctl
endif

.PHONY: fmt
fmt: go ## Run go fmt against code.
ifeq ($(QUICK_BUILD),no)
	$(GO) fmt ./...
endif

.PHONY: vet
vet: go embed-traefik-plugins ## Run go vet against code.
ifeq ($(QUICK_BUILD),no)
	$(GO) vet ./...
endif

##---------------------------------------------------------------------
##@ Test
##---------------------------------------------------------------------
TEST_FILES ?= ./... ./traefik-plugins/src/github.com/cosmo-workspace/cosmoauth/
COVER_PROFILE ?= cover.out
#TEST_OPTS ?= --ginkgo.focus 'Dashboard server \[User\]' -ginkgo.v -ginkgo.progress -test.v > test.out 2>&1

ACTIONLINT_VERSION ?= 1.7.12
.PHONY: lint-actions
lint-actions: ## Lint GitHub Actions workflows with actionlint.
	docker run --rm --network none -v "$(shell pwd):/repo:ro" -w /repo rhysd/actionlint:$(ACTIONLINT_VERSION) -color

.PHONY: clear-snapshots
clear-snapshots: ## Clear snapshots
	-find . -type f | grep __snapshots__ | grep -v "/web/" | grep -v "/charts/" | xargs rm -f

.PHONY: ingressroute.yaml
ingressroute.yaml: helm config/crd/traefik/traefik.io_ingressroutes.yaml
config/crd/traefik/traefik.io_ingressroutes.yaml:
	mkdir -p config/crd/traefik
	$(HELM) dependency update ./charts/cosmo
	tar -xvf ./charts/cosmo/charts/traefik-*.tgz -O traefik/crds/traefik.io_ingressroutes.yaml > config/crd/traefik/traefik.io_ingressroutes.yaml

.PHONY: go-test.env
go-test.env:
	@echo KUBEBUILDER_ASSETS=$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) -p path) > ./.vscode/go-test.env
	@echo PATH=$(PATH) >> ./.vscode/go-test.env

.PHONY: test
test: manifests generate chart-manifests docs fmt vet envtest go-test.env go-test ## Run tests.

.PHONY: go-test
go-test: go ingressroute.yaml kustomize
ifeq ($(QUICK_BUILD),no)
	KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" \
	$(GO) test $(TEST_FILES) -coverpkg="./..." -coverprofile $(COVER_PROFILE) $(TEST_OPTS)
endif

.PHONY: test-all-k8s-versions
test-all-k8s-versions: go manifests generate fmt vet envtest ## Run tests on targeting k8s versions.
ifeq ($(QUICK_BUILD),no)
	-KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use 1.37.x -p path)" $(GO) test ./... -coverprofile $(COVER_PROFILE)
	-KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use 1.36.x -p path)" $(GO) test ./... -coverprofile $(COVER_PROFILE)
	-KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use 1.35.x -p path)" $(GO) test ./... -coverprofile $(COVER_PROFILE)
	-KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use 1.34.x -p path)" $(GO) test ./... -coverprofile $(COVER_PROFILE)
	-KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use 1.33.x -p path)" $(GO) test ./... -coverprofile $(COVER_PROFILE)
endif

.PHONY: clear-snapshots-ui
clear-snapshots-ui: ## Clear snapshots ui
	-find ./web -type f | grep __snapshots__ | xargs rm -f

.PHONY: ui-test
ui-test: ## Run UI tests.
	cd web/dashboard-ui && bun install && bun run test --coverage --run

##---------------------------------------------------------------------
##@ Build
##---------------------------------------------------------------------
.PHONY: manager
manager: go generate fmt vet ## Build manager binary.
	CGO_ENABLED=0 $(GO) build -o bin/manager ./cmd/controller-manager/main.go

.PHONY: cosmoctl
cosmoctl: go generate fmt vet ## Build cosmoctl binary.
	CGO_ENABLED=0 $(GO) build -o bin/cosmoctl ./cmd/cosmoctl/main.go

.PHONY: dashboard
dashboard: go generate fmt vet ## Build dashboard binary.
	CGO_ENABLED=0 $(GO) build -o bin/dashboard ./cmd/dashboard/main.go

.PHONY: update-version
update-version: ## Update the versions in the source and the chart.
ifndef VERSION
	@echo "Usage: make update-version VERSION=v9.9.9"
	@exit 9
else
ifeq ($(shell expr $(VERSION) : '^v[0-9]\+\.[0-9]\+\.[0-9]\+'),0)
	@echo "Usage: make update-version VERSION=v9.9.9"
	@exit 9
endif
endif
	sed -i.bk -e "s/v[0-9]\+.[0-9]\+.[0-9]\+.* cosmo-workspace/${MANAGER_VERSION} cosmo-workspace/" ./cmd/controller-manager/main.go
	sed -i.bk -e "s/v[0-9]\+.[0-9]\+.[0-9]\+.* cosmo-workspace/${DASHBOARD_VERSION} cosmo-workspace/" ./internal/dashboard/root.go
	sed -i.bk -e "s/v[0-9]\+.[0-9]\+.[0-9]\+.* cosmo-workspace/${COSMOCTL_VERSION} cosmo-workspace/" ./internal/cmd/version/version.go
	sed -i.bk \
		-e "s/version: [0-9]\+.[0-9]\+.[0-9]\+.*/version: ${CHART_VERSION:v%=%}/" \
		-e "s/appVersion: v[0-9]\+.[0-9]\+.[0-9]\+.*/appVersion: ${VERSION}/" \
		-e 's;artifacthub.io/prerelease: "\(true\|false\)";artifacthub.io/prerelease: "$(PRERELEASE)";' \
		charts/cosmo/Chart.yaml

##---------------------------------------------------------------------
##@ Run
##---------------------------------------------------------------------

LOG_LEVEL ?= 3

COOKIE_DOMAIN ?= 
COOKIE_SESSION_NAME ?= test-cosmo-auth
COOKIE_HASHkEY  ?= 12345678901234567890123456789012
COOKIE_BLOCKKEY ?= ----+----1----+----2----+----3--


# Run against the configured Kubernetes cluster in ~/.kube/config
.PHONY: run-dashboard
run-dashboard: go generate fmt vet manifests ## Run dashboard against the configured Kubernetes cluster in ~/.kube/config.
ifndef COOKIE_DOMAIN
	@echo "Usage: make run-dashboard COOKIE_DOMAIN=xxxx.xxx"
	@exit 9
endif
	$(GO) run ./cmd/dashboard/main.go \
		--zap-log-level $(LOG_LEVEL) \
		--zap-time-encoding=iso8601 \
		--cookie-session-name=$(COOKIE_SESSION_NAME) \
		--cookie-domain=$(COOKIE_DOMAIN) \
		--cookie-hashkey=$(COOKIE_HASHkEY) \
		--cookie-blockkey=$(COOKIE_BLOCKKEY) \
		--cookie-insecure \
		--insecure

.PHONY: run-dashboard-ui
run-dashboard-ui: ## Run dashboard-ui.
	cd web/dashboard-ui && bun install && bun run start

.PHONY: run
run: go generate fmt vet manifests ## Run controller-manager against the configured Kubernetes cluster in ~/.kube/config.
	$(GO) run ./cmd/controller-manager/main.go \
		--zap-log-level $(LOG_LEVEL) \
		--zap-time-encoding=iso8601 \
		--metrics-bind-address :8085 \
		--metrics-secure=false \
		--cert-dir .

# The tarball has the source of the plugins and their vendor directory, which has pkg/auth/session of this module.
# Rebuild it when any of them or go.mod changes. The directories are prerequisites too, so that a removed file is noticed.
# (vendor is made by the recipe, so it is not a prerequisite. Add a package here when the plugins import another one of this module)
TRAEFIK_PLUGINS_SRC = $(shell find traefik-plugins/src -path '*/vendor' -prune -o -print)
.PHONY: embed-traefik-plugins
embed-traefik-plugins: cmd/controller-manager/traefik-plugins.tar.gz
cmd/controller-manager/traefik-plugins.tar.gz: $(TRAEFIK_PLUGINS_SRC) pkg/auth/session $(wildcard pkg/auth/session/*.go) go.mod
	make -C traefik-plugins/src/github.com/cosmo-workspace/cosmoauth vendor
	cd traefik-plugins && tar zcvf traefik-plugins.tar.gz src/
	mv traefik-plugins/traefik-plugins.tar.gz cmd/controller-manager/

##---------------------------------------------------------------------
##@ Docker build
##---------------------------------------------------------------------
.PHONY: docker-build
docker-build: docker-build-manager docker-build-dashboard ## Build the docker image.

.PHONY: docker-build-manager
docker-build-manager: test ## Build the docker image for controller-manager.
	DOCKER_BUILDKIT=1 docker build . -t ${IMG_MANAGER} -f dockerfile/controller-manager.Dockerfile

.PHONY: docker-build-dashboard
docker-build-dashboard: test ## Build the docker image for dashboard.
	DOCKER_BUILDKIT=1 docker build . -t ${IMG_DASHBOARD} -f dockerfile/dashboard.Dockerfile

.PHONY: docker-push docker-push-manager docker-push-dashboard
docker-push: docker-push-manager docker-push-dashboard ## Build the docker image.

REGISTORY ?= ghcr.io/cosmo-workspace

docker-push-manager: docker-build-manager ## push cosmo contoller-manager image.
	docker tag ${IMG_MANAGER} ${REGISTORY}/${IMG_MANAGER}
	docker push ${REGISTORY}/${IMG_MANAGER}

docker-push-dashboard: docker-build-dashboard ## push cosmo dashboard image.
	docker tag ${IMG_DASHBOARD} ${REGISTORY}/${IMG_DASHBOARD}
	docker push ${REGISTORY}/${IMG_DASHBOARD}

##---------------------------------------------------------------------
##@ Deployment
##---------------------------------------------------------------------
ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: manifests kustomize ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crd | kubectl apply -f -

.PHONY: uninstall
uninstall: manifests kustomize ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/crd | kubectl delete --ignore-not-found=$(ignore-not-found) -f -

##---------------------------------------------------------------------
##@ Build Dependencies
##---------------------------------------------------------------------

## Tool Versions
GO_VERSION ?= 1.27.4
KUSTOMIZE_VERSION ?= v5.8.3
CONTROLLER_TOOLS_VERSION ?= v0.23.0
# setup-envtest of the same release as controller-runtime
ENVTEST_VERSION ?= v0.25.3
HELM_DOCS_VERSION ?= v1.15.1
CRD_REF_DOCS_VERSION ?= v0.3.0

# ENVTEST_K8S_VERSION refers to the version of kubebuilder assets to be downloaded by envtest binary.
ENVTEST_K8S_VERSION ?= 1.37.x

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

export PATH := $(LOCALBIN):$(PATH)

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif
GO ?= $(GOBIN)/go$(GO_VERSION)

## Tool Binaries
KUSTOMIZE ?= $(LOCALBIN)/kustomize
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
ENVTEST ?= $(LOCALBIN)/setup-envtest
HELM ?= $(LOCALBIN)/helm
HELM_DOCS ?= $(LOCALBIN)/helm-docs
CRD_REF_DOCS ?= $(LOCALBIN)/crd-ref-docs

# Each version of the tools is kept as bin/<tool>-<version> and bin/<tool> links to it, so a new version is installed.
# The link is made every time, so that it also follows the version when it goes back (for example, on another branch).
# kustomize and helm are downloaded from their releases and checked with their checksums
# (in the same way as k3d, helm and kubectl in hack/local-run-test/Makefile).
HELM_VERSION ?= v3.22.0
TOOLS_ARCH := $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
# retry when GitHub or the other servers refuse a download for a moment
CURL := curl -fsSL --retry 5 --retry-delay 3 --retry-all-errors

# the archives are kept as bin/<tool>-<version>.tar.gz
KUSTOMIZE_RELEASE := https://github.com/kubernetes-sigs/kustomize/releases/download/kustomize%2F$(KUSTOMIZE_VERSION)
.PHONY: kustomize
kustomize: $(LOCALBIN) $(KUSTOMIZE)-$(KUSTOMIZE_VERSION) ## Download kustomize locally if necessary.
	@ln -sfn $(notdir $(KUSTOMIZE))-$(KUSTOMIZE_VERSION) $(KUSTOMIZE)
$(KUSTOMIZE)-$(KUSTOMIZE_VERSION):
	$(CURL) -o $@.tar.gz $(KUSTOMIZE_RELEASE)/kustomize_$(KUSTOMIZE_VERSION)_linux_$(TOOLS_ARCH).tar.gz
	echo "$$($(CURL) $(KUSTOMIZE_RELEASE)/checksums.txt | \
		awk '$$2 == "kustomize_$(KUSTOMIZE_VERSION)_linux_$(TOOLS_ARCH).tar.gz" {print $$1}')  $@.tar.gz" | sha256sum -c -
	tar -xzf $@.tar.gz -O kustomize > $@.download
	chmod +x $@.download && mv $@.download $@

.PHONY: controller-gen
controller-gen: go $(LOCALBIN) $(CONTROLLER_GEN)-$(CONTROLLER_TOOLS_VERSION) ## Download controller-gen locally if necessary.
	@ln -sfn $(notdir $(CONTROLLER_GEN))-$(CONTROLLER_TOOLS_VERSION) $(CONTROLLER_GEN)
$(CONTROLLER_GEN)-$(CONTROLLER_TOOLS_VERSION):
	$(call go-install-tool,sigs.k8s.io/controller-tools/cmd/controller-gen,$(CONTROLLER_TOOLS_VERSION))

.PHONY: envtest
envtest: go $(LOCALBIN) $(ENVTEST)-$(ENVTEST_VERSION) ## Download envtest-setup locally if necessary.
	@ln -sfn $(notdir $(ENVTEST))-$(ENVTEST_VERSION) $(ENVTEST)
$(ENVTEST)-$(ENVTEST_VERSION):
	$(call go-install-tool,sigs.k8s.io/controller-runtime/tools/setup-envtest,$(ENVTEST_VERSION))

.PHONY: helm-docs
helm-docs: go $(LOCALBIN) $(HELM_DOCS)-$(HELM_DOCS_VERSION) ## Download helm-docs locally if necessary.
	@ln -sfn $(notdir $(HELM_DOCS))-$(HELM_DOCS_VERSION) $(HELM_DOCS)
$(HELM_DOCS)-$(HELM_DOCS_VERSION):
	$(call go-install-tool,github.com/norwoodj/helm-docs/cmd/helm-docs,$(HELM_DOCS_VERSION))

.PHONY: crd-ref-docs
crd-ref-docs: go $(LOCALBIN) $(CRD_REF_DOCS)-$(CRD_REF_DOCS_VERSION) ## Download crd-ref-docs locally if necessary.
	@ln -sfn $(notdir $(CRD_REF_DOCS))-$(CRD_REF_DOCS_VERSION) $(CRD_REF_DOCS)
$(CRD_REF_DOCS)-$(CRD_REF_DOCS_VERSION):
	$(call go-install-tool,github.com/elastic/crd-ref-docs,$(CRD_REF_DOCS_VERSION))

# Install a Go tool as bin/<tool>-<version> (the target).
# $(1): the package, $(2): the version
define go-install-tool
	rm -rf $@.tmp
	GOBIN=$@.tmp $(GO) install $(1)@$(2)
	mv $@.tmp/$(notdir $(1)) $@ && rm -rf $@.tmp
endef

.PHONY: helm
helm: $(LOCALBIN) $(HELM)-$(HELM_VERSION) ## Download helm locally if necessary.
	@ln -sfn $(notdir $(HELM))-$(HELM_VERSION) $(HELM)
$(HELM)-$(HELM_VERSION):
	$(CURL) -o $@.tar.gz https://get.helm.sh/helm-$(HELM_VERSION)-linux-$(TOOLS_ARCH).tar.gz
	echo "$$($(CURL) https://get.helm.sh/helm-$(HELM_VERSION)-linux-$(TOOLS_ARCH).tar.gz.sha256sum | cut -d ' ' -f 1)  $@.tar.gz" | sha256sum -c -
	tar -xzf $@.tar.gz -O linux-$(TOOLS_ARCH)/helm > $@.download
	chmod +x $@.download && mv $@.download $@

.PHONY: go
go: $(GO)
$(GO): 
	go install golang.org/dl/go$(GO_VERSION)@latest
	$(GO) download

.PHONY: configure
configure: kustomize controller-gen envtest helm-docs crd-ref-docs
