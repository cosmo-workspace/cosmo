
# fail a recipe when any command of a pipe fails (e.g. kustomize in webhook.yaml)
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

HELM = ../bin/helm
KUSTOMIZE = ../bin/kustomize
# use the helm of bin/ (also for the plugin chartsnap)
export PATH := $(abspath ../bin):$(PATH)

.PHONY: all helm kustomize helm-dependency-update chartsnap test test-list crd cosmo-username-headers-addon.yaml webhook.yaml

# Copy the generated CRDs, the webhook manifests and the default UserAddon into the chart (also run by `make test`
# in the root).
all: crd cosmo-username-headers-addon.yaml webhook.yaml

# The paths are passed explicitly, so that HELM, KUSTOMIZE or LOCALBIN given to this Makefile does not change where
# the root Makefile installs them.
helm:
	$(MAKE) -C ../ helm HELM=$(abspath ../bin/helm) LOCALBIN=$(abspath ../bin)

kustomize:
	$(MAKE) -C ../ kustomize KUSTOMIZE=$(abspath ../bin/kustomize) LOCALBIN=$(abspath ../bin)

helm-dependency-update: helm
	cd cosmo; ../$(HELM) dependency update

CHARTSNAP_VERSION ?= v0.6.0

# Installed with the command in the README of chartsnap (for Helm 3). Its install hook downloads the binary
# from the GitHub releases without retrying, and a failed hook leaves the plugin without the binary.
# So skip a working install of the version, and otherwise remove a broken one and retry.
chartsnap: helm
	@if [ "$$(helm plugin list | awk '$$1 == "chartsnap" {print "v" $$2}')" = "$(CHARTSNAP_VERSION)" ] && \
		[ -x "$$(helm env HELM_PLUGINS)/helm-chartsnap/bin/chartsnap" ]; then \
		echo "chartsnap $(CHARTSNAP_VERSION) is installed"; exit 0; \
	fi; \
	for i in 1 2 3 4 5; do \
		helm plugin uninstall chartsnap >/dev/null 2>&1 || true; \
		helm plugin install https://github.com/jlandowner/helm-chartsnap --version $(CHARTSNAP_VERSION) && exit 0; \
		echo "failed to install chartsnap ($$i/5)"; sleep 5; \
	done; \
	exit 1

TEST_VALUES ?= cosmo/test

test: helm chartsnap helm-dependency-update
	helm chartsnap -c cosmo --values $(TEST_VALUES) -n cosmo-system $(CHARTSNAP_OPT)

test-list:
	grep -R '{{[-|] if .*}}' cosmo/templates/* | grep .Values | awk -F':' '{print $$2}' | sed -n 's/.*\(.Values[^ ]*\).*/\1/p' | tr -d ')' | sort | uniq | awk -F'.Values.' '{print $$2}' > cosmo/test/if-values.list

crd:
	cp ../config/crd/bases/* cosmo/crds/

ADDON_YAML ?= cosmo/templates/cosmo-username-headers-addon.yaml

# The generated files are written into ../bin/ (ignored by git) first, so that a failure leaves the chart as it was.
cosmo-username-headers-addon.yaml:
	mkdir -p ../bin
	echo '{{- if .Values.installDefaultUserAddon }}' > ../bin/addon.yaml.tmp
	cat ../config/user-addon/traefik-middleware/cosmo-username-headers-addon.yaml \
		| sed -e 's/{{INSTANCE}}/{{ print "{{INSTANCE}}" }}/g' \
		| sed -e 's/{{TEMPLATE}}/{{ print "{{TEMPLATE}}" }}/g' \
		| sed -e 's/{{NAMESPACE}}/{{ print "{{NAMESPACE}}" }}/g' \
		| sed -e 's/{{USER_NAME}}/{{ print "{{USER_NAME}}" }}/g' >> ../bin/addon.yaml.tmp
	echo '{{- end }}' >> ../bin/addon.yaml.tmp
	mv ../bin/addon.yaml.tmp $(ADDON_YAML)

WEBHOOK_CHART_YAML ?= cosmo/templates/controller-manager/webhook.yaml
webhook.yaml: kustomize
	mkdir -p ../bin
	$(KUSTOMIZE) build ../config/webhook-chart \
		| sed -e 's/namespace: system/namespace: {{ .Release.Namespace }}/g' \
		| sed -z 's;apiVersion: v1\nkind: Service\nmetadata:\n  name: cosmo-webhook-service\n  namespace: {{ .Release.Namespace }}\nspec:\n  ports:\n  - port: 443\n    targetPort: 9443\n  selector:\n    control-plane: controller-manager\n---;{{ $$tls := fromYaml ( include "cosmo.webhook.gen-certs" . ) }}\n---\n{{- if $$.Values.controllerManager.webhook.enabled }};g' \
		| sed -z 's;metadata:\n;metadata:\n{{- if $$.Values.certManager.enabled }}\n  annotations:\n    cert-manager.io/inject-ca-from: {{ .Release.Namespace }}/cosmo-webhook-cert\n  {{- end }}\n  labels:\n    {{- include "cosmo.labels" . | nindent 4 }}\n;g' \
		| sed -z 's;clientConfig:;clientConfig:\n    {{- if not $$.Values.certManager.enabled }}\n    caBundle: {{ $$tls.caCert }}\n    {{- end }};g' > ../bin/webhook.yaml.tmp
	echo '{{- end }}' >> ../bin/webhook.yaml.tmp
	mv ../bin/webhook.yaml.tmp $(WEBHOOK_CHART_YAML)
