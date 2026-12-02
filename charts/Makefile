
HELM = ../bin/helm
KUSTOMIZE = ../bin/kustomize

all: crd cosmo-username-headers-addon.yaml webhook.yaml

helm:
	make -C ../ helm

helm-dependency-update:
	cd cosmo; ../$(HELM) dependency update

CHARTSNAP_VERSION ?= v0.6.0

# Installed with the command in the README of chartsnap (for Helm 3). Its install hook downloads the binary
# from the GitHub releases without retrying, and a failed hook leaves the plugin without the binary.
# So skip a working install of the version, and otherwise remove a broken one and retry.
chartsnap:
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

test: chartsnap helm helm-dependency-update
	helm chartsnap -c cosmo --values $(TEST_VALUES) -n cosmo-system $(CHARTSNAP_OPT)

test-list:
	grep -R '{{[-|] if .*}}' cosmo/templates/* | grep .Values | awk -F':' '{print $$2}' | sed -n 's/.*\(.Values[^ ]*\).*/\1/p' | tr -d ')' | sort | uniq | awk -F'.Values.' '{print $$2}' > cosmo/test/if-values.list

crd:
	cp ../config/crd/bases/* cosmo/crds/

ADDON_YAML ?= cosmo/templates/cosmo-username-headers-addon.yaml

cosmo-username-headers-addon.yaml:
	echo '{{- if .Values.installDefaultUserAddon }}' > $(ADDON_YAML)
	cat ../config/user-addon/traefik-middleware/cosmo-username-headers-addon.yaml \
		| sed -e 's/{{INSTANCE}}/{{ print "{{INSTANCE}}" }}/g' \
		| sed -e 's/{{TEMPLATE}}/{{ print "{{TEMPLATE}}" }}/g' \
		| sed -e 's/{{NAMESPACE}}/{{ print "{{NAMESPACE}}" }}/g' \
		| sed -e 's/{{USER_NAME}}/{{ print "{{USER_NAME}}" }}/g' >> $(ADDON_YAML)
	echo '{{- end }}' >> $(ADDON_YAML)

WEBHOOK_CHART_YAML ?= cosmo/templates/controller-manager/webhook.yaml
webhook.yaml:
	$(KUSTOMIZE) build ../config/webhook-chart \
		| sed -e 's/namespace: system/namespace: {{ .Release.Namespace }}/g' \
		| sed -z 's;apiVersion: v1\nkind: Service\nmetadata:\n  name: cosmo-webhook-service\n  namespace: {{ .Release.Namespace }}\nspec:\n  ports:\n  - port: 443\n    targetPort: 9443\n  selector:\n    control-plane: controller-manager\n---;{{ $$tls := fromYaml ( include "cosmo.webhook.gen-certs" . ) }}\n---\n{{- if $$.Values.controllerManager.webhook.enabled }};g' \
		| sed -z 's;metadata:\n;metadata:\n{{- if $$.Values.certManager.enabled }}\n  annotations:\n    cert-manager.io/inject-ca-from: {{ .Release.Namespace }}/cosmo-webhook-cert\n  {{- end }}\n  labels:\n    {{- include "cosmo.labels" . | nindent 4 }}\n;g' \
		| sed -z 's;clientConfig:;clientConfig:\n    caBundle: {{ if not $$.Values.certManager.enabled -}}{{ $$tls.caCert }}{{- else -}}Cg=={{ end }};g' > $(WEBHOOK_CHART_YAML)
	echo '{{- end }}' >> $(WEBHOOK_CHART_YAML)
