GO_VERSION ?= 1.27.4
K3S_VERSION ?= v1.37.2-k3s1

SHELL := /bin/bash
BIN := $(shell pwd)/bin
PROJ_BIN := $(abspath $(shell pwd)/../../bin)
export BIN_DIR := $(BIN)
export PATH := $(BIN):$(PROJ_BIN):$(PATH)
export KUBECONFIG := $(BIN)/kubeconfig
unexport KUBERNETES_SERVICE_PORT
unexport KUBERNETES_SERVICE_HOST
unexport KUBERNETES_PORT

##---------------------------------------------------------------------
##@ General
##---------------------------------------------------------------------
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##---------------------------------------------------------------------
##@ show variables
##---------------------------------------------------------------------
# To access services on k3d in code-server from outside the cluster,
# DNS `*.domain.name` must be configured to be name-resolved to Ingress for code-server
# and to be routed to code-sever Pod's 15000 port

# In code-server, the URL can be got in the env $VSCODE_PROXY_URI (e.g. `https://example.domain.name/proxy/{{port}}`)
# COSMO Dashboard on k3d is configured to be available at `https://dash-k3d-example.domain.name`
VSCODE_PROXY_URI ?= $$VSCODE_PROXY_URI
PARENT_URLBASE ?= $(shell echo $(VSCODE_PROXY_URI) | grep -Po "(?<=://)[^\.]*")
DOMAIN ?= $(shell echo $(VSCODE_PROXY_URI) | grep -Po "(?<=\.)[^/]*")
DEFAULT_URLBASE_HOST := {{NETRULE}}-{{WORKSPACE}}-{{USER}}-k3d-$(PARENT_URLBASE)
K3D_URLBASE := k3d-$(PARENT_URLBASE).$(DOMAIN)
DASHBOARD_HOST := dash-k3d-$(PARENT_URLBASE)
DASHBOARD_URL := https://$(DASHBOARD_HOST).$(DOMAIN)
SIGNIN_URL := https://$(DASHBOARD_HOST).$(DOMAIN)/\#/signin
TRAEFIK_DASHBOARD_HOST := traefik-dashboard-$(K3D_URLBASE)
TRAEFIK_DASHBOARD_URL := https://$(TRAEFIK_DASHBOARD_HOST)/
ARGOCD_HOST := argocd-$(K3D_URLBASE)
ARGOCD_URL := https://$(ARGOCD_HOST)
AUTHENTIK_HOST := authentik-$(K3D_URLBASE)
AUTHENTIK_URL := https://$(AUTHENTIK_HOST)

show-url: ## show-url
	@echo ----------------------------------------------------
	@echo "DOMAIN                : $(DOMAIN)"
	@echo "PARENT_URLBASE        : $(PARENT_URLBASE)"
	@echo "DEFAULT_URLBASE_HOST  : $(DEFAULT_URLBASE_HOST)"
	@echo "DASHBOARD_URL         : $(DASHBOARD_URL)"
	@echo "SIGNIN_URL            : $(SIGNIN_URL)"
	@echo "TRAEFIK_DASHBOARD_URL : $(TRAEFIK_DASHBOARD_URL)"
	@echo "ARGOCD_URL            : $(ARGOCD_URL)"
	@echo "AUTHENTIK_URL         : $(AUTHENTIK_URL)"
	@echo ----------------------------------------------------

##---------------------------------------------------------------------
##@ Batch processing
##---------------------------------------------------------------------
.PHONY: create-all delete-all
.PHONY: docker-build-all
.PHONY: install-all uninstall-all

create-all: create-cluster docker-build-all install-all apply-template add-user add-workspace ## Create all
delete-all: delete-cluster ## Delete all

docker-build-all: docker-build-manager docker-build-dashboard ## Docker build all

install-all: install-cosmo ## Install cosmo resources.
uninstall-all: uninstall-cosmo ## Uninstall cosmo resources.

##---------------------------------------------------------------------
##@ Kubernetes environment
##---------------------------------------------------------------------
CLUSTER_NAME := cosmo
.PHONY: create-cluster delete-cluster create-k3d-cluster deploy-cert-manager deploy-local-ca ca-bundle deploy-argocd undeploy-argocd install-authentik

# ports
#   389  : ldap port.
#   636  : ldaps port.
#   15000: traefik web entrypoint 80.
#   15443: traefik websecure entrypoint 443.
#   30080: argocd nodeport
create-k3d-cluster: k3d kubectl  ## Create k3s cluster.
	@echo ====== $@ ======
	@k3d cluster list $(CLUSTER_NAME) > /dev/null 2>&1 && echo "This cluster has already been created" || { \
		k3d cluster create $(CLUSTER_NAME) \
			-i rancher/k3s:$(K3S_VERSION) \
			--api-port 43000 \
			-p "389:30389@loadbalancer" \
			-p "636:30636@loadbalancer" \
			-p "15000:80@loadbalancer" \
			-p "15443:443@loadbalancer" \
			-p "30080:30080@loadbalancer" \
			--registry-create cosmo.io:0.0.0.0:5000 \
			--agents 2 \
			--k3s-arg "-v=2@server:*" \
			--k3s-arg "--disable=local-storage@server:*" \
			--k3s-arg "--disable=traefik@server:*" ; \
	}
deploy-cert-manager: create-k3d-cluster helm ## Deploy cert-manager.
	@echo ====== $@ ======
	helm repo add jetstack https://charts.jetstack.io
	helm repo update
	helm upgrade --install cert-manager jetstack/cert-manager --namespace cert-manager \
		--create-namespace --version v1.21.3 --set crds.enabled=true --wait

# The CA of local-run-test (manifests/local-ca.yaml), and the CAs of the system with it.
# The bundle is a copy: run make ca-bundle again after the CAs of the system are updated.
LOCAL_CA_FILE := $(BIN)/local-run-test-ca.crt
CA_BUNDLE_FILE := $(BIN)/ca-bundle.crt
# cosmoctl without -k, through the dashboard on $(DASHBOARD_URL), whose certificate is from the CA
COSMOCTL_DASH := SSL_CERT_FILE=$(CA_BUNDLE_FILE) cosmoctl
SYSTEM_CA_FILE ?= $(firstword $(wildcard /etc/ssl/certs/ca-certificates.crt /etc/pki/tls/certs/ca-bundle.crt /etc/ssl/ca-bundle.pem /etc/ssl/cert.pem))

deploy-local-ca: deploy-cert-manager kubectl ## Create the CA of local-run-test and a certificate for *.$(DOMAIN), the default of Traefik.
	@echo ====== $@ ======
	@test -n "$(DOMAIN)" || { echo "DOMAIN is empty: set VSCODE_PROXY_URI, or DOMAIN and PARENT_URLBASE"; exit 1; }
	@echo "$(DOMAIN)" | grep -qiE '^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$$' || \
		{ echo "DOMAIN is not a host name: $(DOMAIN)"; exit 1; }
	kubectl get ns cosmo-system || kubectl create ns cosmo-system
	@# retry while the webhook of cert-manager is not ready, and show the error if it never works
	for i in $$(seq 30); do kubectl apply -f <(sed -e 's/$${DOMAIN}/$(DOMAIN)/g' ./manifests/local-ca.yaml) && exit 0; sleep 2; done; \
		kubectl apply -f <(sed -e 's/$${DOMAIN}/$(DOMAIN)/g' ./manifests/local-ca.yaml)
	kubectl wait certificate -n cosmo-system local-run-test-wildcard --for=condition=Ready --timeout=120s
	$(MAKE) ca-bundle

ca-bundle: bin kubectl ## Write the CA of local-run-test to bin/, and bin/ca-bundle.crt with the CAs of the system.
	@echo ====== $@ ======
	@test -n "$(SYSTEM_CA_FILE)" || { echo "No CA file of the system is found: set SYSTEM_CA_FILE"; exit 1; }
	kubectl get secret -n cert-manager local-run-test-ca -o jsonpath='{.data.tls\.crt}' | base64 -d > $(LOCAL_CA_FILE)
	grep -q 'BEGIN CERTIFICATE' $(LOCAL_CA_FILE)
	cat $(SYSTEM_CA_FILE) $(LOCAL_CA_FILE) > $(CA_BUNDLE_FILE)
	@echo "CA: $(LOCAL_CA_FILE)"


ARGOCD_LOCAL_URL := localhost:30080
# argocd value.yaml https://github.com/argoproj/argo-helm/blob/main/charts/argo-cd/values.yaml
deploy-argocd: create-k3d-cluster helm argocd ## Deploy argocd.
	@echo ====== $@ ======
	helm repo add argo https://argoproj.github.io/argo-helm
	helm repo update
	helm template -n argocd --create-namespace argocd argo/argo-cd --version $(ARGOCD_CHART_VERSION) \
		--set configs.params."server\.insecure"=true \
		--set server.service.type=NodePort \
		--set server.service.nodePortHttp=30080 \
		> ./bin/argocd.manifest.yaml
	helm upgrade --install -n argocd --create-namespace argocd argo/argo-cd --version $(ARGOCD_CHART_VERSION) \
		--set configs.params."server\.insecure"=true \
		--set server.service.type=NodePort \
		--set server.service.nodePortHttp=30080 \
		--wait
	@echo ====== wait argocd ======
	until (kubectl get po -n argocd -l app.kubernetes.io/name=argocd-server  | grep argocd-server) do sleep 1; done
	kubectl wait po -n argocd -l app.kubernetes.io/name=argocd-server --for condition=Ready
	kubectl get po -n argocd
	@echo ====== argocd-setting ======
	bash -c "[[ -f ~/.config/argocd/config ]] && chmod 600 ~/.config/argocd/config || echo init"
	@argocd login $(ARGOCD_LOCAL_URL) --grpc-web --plaintext --username admin --password vvvvvvvv > /dev/null 2>&1 && \
		echo "Initial password has already been changed" || { \
		echo ====== login argocd ====== && \
		INITIAL_PW=$$(kubectl -n argocd get secret/argocd-initial-admin-secret -o jsonpath="{.data.password}" | base64 -d) && \
		argocd login $(ARGOCD_LOCAL_URL) --grpc-web --plaintext --username admin --password $${INITIAL_PW} && \
		echo ====== argocd password change ====== && \
		argocd account update-password --account admin --current-password $${INITIAL_PW} --new-password vvvvvvvv && \
		echo "Initial password has been changed" \
		; \
	}
	@echo ----------------------------------------------------
	@echo "url  : $(ARGOCD_URL)"
	@echo "user : admin"
	@echo "pass : vvvvvvvv"
	@echo ----------------------------------------------------

undeploy-argocd: ## Undeploy argocd.
	helm uninstall -n argocd argocd


install-openldap: kubectl ## Install openldap (manifests/openldap.yaml, the image of hack/openldap).
	@echo ====== $@ ======
	docker build ../openldap -t localhost:5000/cosmo-openldap:local
	docker push localhost:5000/cosmo-openldap:local
	kubectl get ns cosmo-system || kubectl create ns cosmo-system
	kubectl apply -f ./manifests/openldap.cert.yaml
	kubectl apply -f ./manifests/openldap.yaml
	kubectl rollout restart deploy -n cosmo-system open-ldap
	kubectl rollout status deploy -n cosmo-system open-ldap --timeout=180s
	@echo ----------------------------------------------------
	@echo "url   : ldap://localhost:389, ldaps://localhost:636"
	@echo "admin : cn=admin,dc=cosmows,dc=dev"
	@echo "users : ldapuser1, ldapuser2 (cn=<user>,ou=users,dc=cosmows,dc=dev)"
	@echo ----------------------------------------------------


# For a cluster created before the chart openldap-stack-ha was replaced with manifests/openldap.yaml.
remove-openldap-chart: kubectl ## Remove the OpenLDAP of the old chart (openldap-stack-ha by Argo CD). Run install-openldap next.
	-kubectl delete application -n argocd open-ldap
	-kubectl delete -n cosmo-system statefulset/open-ldap service/open-ldap service/open-ldap-headless \
		deployment/open-ldap-phpldapadmin service/open-ldap-phpldapadmin ingress/open-ldap-phpldapadmin \
		configmap/open-ldap-phpldapadmin configmap/open-ldap-replication-acls configmap/open-ldap-env \
		secret/open-ldap secret/open-ldap-ltb-passwd --ignore-not-found


install-authentik: deploy-argocd ## Install authentik. (optional)
	kubectl apply -f <(sed -e 's/$${AUTHENTIK_HOST}/$(AUTHENTIK_HOST)/g' ./manifests/authentik.app.yaml )
	@echo ----------------------------------------------------
	@echo "initial setup url : $(AUTHENTIK_URL)/if/flow/initial-setup/"
	@echo "user : admin"
	@echo "pass : vvvvvvvv"
	@echo ----------------------------------------------------

create-cluster: create-k3d-cluster deploy-cert-manager deploy-local-ca deploy-argocd install-openldap  ## Create k3s cluster.

delete-cluster: k3d  ## Delete k3s cluster.
	@echo ====== $@ ======
	-@k3d cluster delete $(CLUSTER_NAME)
	rm -f $(LOCAL_CA_FILE) $(CA_BUNDLE_FILE)


##---------------------------------------------------------------------
##@ Docker image build
##---------------------------------------------------------------------
IMAGE_TAG ?= latest
MANAGER_IMAGE_TAG   ?= $(IMAGE_TAG)
DASHBOARD_IMAGE_TAG ?= $(IMAGE_TAG)
TRAEFIK_PLUGINS_IMAGE_TAG ?= $(IMAGE_TAG)

.PHONY: docker-build-manager docker-build-dashboard docker-cache-clear

docker-build-manager: ## build & push cosmo contoller-manager image.
	@echo ====== $@ ======
	cd ../.. && make docker-build-manager VERSION=$(MANAGER_IMAGE_TAG) QUICK_BUILD=yes
	docker tag cosmo-controller-manager:$(MANAGER_IMAGE_TAG) localhost:5000/cosmo-controller-manager:$(MANAGER_IMAGE_TAG)
	docker push localhost:5000/cosmo-controller-manager:$(MANAGER_IMAGE_TAG)
	docker rmi cosmo-controller-manager:$(MANAGER_IMAGE_TAG)
	k3d image import localhost:5000/cosmo-controller-manager:$(MANAGER_IMAGE_TAG) -c $(CLUSTER_NAME)
	-kubectl rollout restart deploy -n cosmo-system cosmo-controller-manager

docker-build-dashboard: ## build & push cosmo dashboard image.
	@echo ====== $@ ======
	cd ../.. && make docker-build-dashboard VERSION=$(DASHBOARD_IMAGE_TAG) QUICK_BUILD=yes
	docker tag cosmo-dashboard:$(DASHBOARD_IMAGE_TAG) localhost:5000/cosmo-dashboard:$(DASHBOARD_IMAGE_TAG)
	docker push localhost:5000/cosmo-dashboard:$(DASHBOARD_IMAGE_TAG)
	docker rmi cosmo-dashboard:$(DASHBOARD_IMAGE_TAG)
	k3d image import localhost:5000/cosmo-dashboard:$(DASHBOARD_IMAGE_TAG) -c $(CLUSTER_NAME)
	-kubectl rollout restart deploy -n cosmo-system cosmo-dashboard

docker-cache-clear: ## docker cache clear.
	-docker system df
	-docker images
	-docker rmi `docker images -f "dangling=true" -q`
	-docker builder prune -f
	-docker system df
	-docker images

##---------------------------------------------------------------------
##@ Install cosmo to k8s
##---------------------------------------------------------------------
.PHONY: install-cosmo   uninstall-cosmo

LOGLEVEL ?= info

install-cosmo: #helm kubectl docker-build-manager docker-build-dashboard ## Install cosmo resources.
	@echo ====== $@ ======
	helm dependency update ../../charts/cosmo
	helm upgrade --install cosmo ../../charts/cosmo \
		-n cosmo-system --create-namespace \
		--wait \
		--set domain="\$(DOMAIN)" \
		--set urlbase.host="\$(DEFAULT_URLBASE_HOST)" \
		--set controllerManager.image.repository=cosmo.io:5000/cosmo-controller-manager \
		--set controllerManager.image.tag=$(MANAGER_IMAGE_TAG) \
		--set controllerManager.image.pullPolicy=Always \
		--set controllerManager.logging.level=$(LOGLEVEL) \
		--set dashboard.image.repository=cosmo.io:5000/cosmo-dashboard \
		--set dashboard.image.tag=$(DASHBOARD_IMAGE_TAG) \
		--set dashboard.image.pullPolicy=Always \
		--set dashboard.ingressRoute.host=$(DASHBOARD_HOST) \
		--set dashboard.auth.ldap.enabled=true \
		--set dashboard.auth.ldap.url="ldaps://open-ldap.cosmo-system.svc.cluster.local" \
		--set dashboard.auth.ldap.bindDn="cn=%s\,ou=users\,dc=cosmows\,dc=dev" \
		--set dashboard.auth.ldap.tls.secretName=openldap-cert \
    	--set dashboard.auth.ldap.searchBindDN="cn=admin\,dc=cosmows\,dc=dev" \
    	--set dashboard.auth.ldap.searchBindPassword="vvvvvvvv" \
    	--set dashboard.auth.ldap.searchBaseDN="dc=cosmows\,dc=dev" \
    	--set dashboard.auth.ldap.searchFilter="(uid=\%s)" \
		--set dashboard.logging.level=$(LOGLEVEL) \
	 	-f ./charts/traefik.values.yaml \
		--set traefik.ingressRoute.dashboard.matchRule="Host(\`$(TRAEFIK_DASHBOARD_HOST)\`)" \


install-cosmo-local: helm kubectl ## Install cosmo resources.
	@echo ====== $@ ======
	helm upgrade --install cosmo ../../charts/cosmo \
		-n cosmo-system --create-namespace \
		--set domain="\$(DOMAIN)" \
		--set urlbase.host="\$(DEFAULT_URLBASE_HOST)" \
		--set controllerManager.image.repository=cosmo.io:5000/cosmo-controller-manager \
		--set controllerManager.image.tag=$(MANAGER_IMAGE_TAG) \
		--set controllerManager.image.pullPolicy=Always \
		--set controllerManager.replicaCount=0 \
		--set controllerManager.localRunTest.enabled=true \
		--set controllerManager.localRunTest.webhookEndpoint.ip=$(shell hostname -i) \
		--set controllerManager.localRunTest.webhookEndpoint.port=9443 \
		--set dashboard.image.repository=cosmo.io:5000/cosmo-dashboard \
		--set dashboard.image.tag=$(DASHBOARD_IMAGE_TAG) \
		--set dashboard.image.pullPolicy=Always \
		--set dashboard.ingressRoute.host=$(DASHBOARD_HOST) \
		--set dashboard.auth.ldap.enabled=false \
		--set dashboard.tls.enabled=false \
		--set dashboard.replicaCount=0 \
		--set dashboard.localRunTest.enabled=true \
		--set dashboard.localRunTest.dashboardEndpoint.ip=$(shell hostname -i) \
		--set dashboard.localRunTest.dashboardEndpoint.uiServerPort=3000 \
		--set dashboard.localRunTest.dashboardEndpoint.serverPort=8443 \
	 	-f ./charts/traefik.values.yaml \
		--set traefik.ingressRoute.dashboard.matchRule="Host(\`$(TRAEFIK_DASHBOARD_HOST)\`)" \


uninstall-cosmo: helm  ## Uninstall cosmo resources.
	@echo ====== $@ ======
	-helm uninstall  -n cosmo-system cosmo

uninstall-cosmo-all: helm delete-cosmo-resources uninstall-cosmo delete-cosmo-crd## Uninstall cosmo all resources.
	-kubectl delete ns cosmo-system

apply-template: kubectl cosmoctl ## Apply template.
	@echo ====== $@ ======
	for i in `ls ../../example/useraddons/*/*.yaml`; do until (kubectl apply -f $$i) do sleep 1; done; done
	for i in `ls ../../example/workspaces/*.yaml`; do until (kubectl apply -f $$i) do sleep 1; done; done
	$(MAKE) -C templates/dev-code-server apply
	kubectl apply -f templates/iamserviceaccount/addon.yaml


add-user: kubectl cosmoctl ## add user
	@echo ====== $@ ======
	-cosmoctl -k user create tom --privileged --force 2> /dev/null
	-cosmoctl -k user create gryffindor-dev --role "gryffindor" --addon resource-limitter --addon gryffindor-serviceaccount --force 2> /dev/null
	-cosmoctl -k user create gryffindor-admin --role "gryffindor-admin" --addon resource-limitter --addon gryffindor-serviceaccount --force 2> /dev/null
	-cosmoctl -k user create slytherin-dev --role "slytherin" --force 2> /dev/null
	-cosmoctl -k user create slytherin-admin --role "slytherin-admin" --force 2> /dev/null
	-cosmoctl -k user create grytherin --role "gryffindor,slytherin" --addon resource-limitter --addon gryffindor-serviceaccount --force 2> /dev/null
	-cosmoctl -k user create ldapuser1 --privileged --auth-type ldap --force 2> /dev/null
	-echo vvv      | cosmoctl -k user change-password --password-stdin tom
	-echo xxxxxxxx | cosmoctl -k user change-password --password-stdin gryffindor-dev
	-echo xxxxxxxx | cosmoctl -k user change-password --password-stdin gryffindor-admin
	-echo xxxxxxxx | cosmoctl -k user change-password --password-stdin slytherin-dev
	-echo xxxxxxxx | cosmoctl -k user change-password --password-stdin slytherin-admin
	-echo xxxxxxxx | cosmoctl -k user change-password --password-stdin grytherin
	echo vvv       | $(COSMOCTL_DASH) login tom --password-stdin --dashboard-url $(DASHBOARD_URL)

add-workspace: kubectl cosmoctl ## add workspace
	@echo ====== $@ ======
	-$(COSMOCTL_DASH) workspace create --force --template=dev-code-server ws1
	-cosmoctl -k workspace create --force --user=ldapuser1 --template=dev-code-server ldapws1
	sleep 5
	-$(COSMOCTL_DASH) ws upsert-network ws1 --port=7701 --host-prefix proxy1 --path /
	sleep 1
	-$(COSMOCTL_DASH) ws upsert-network ws1 --port=7701 --host-prefix proxy1 --path /aaa
	sleep 1
	-$(COSMOCTL_DASH) ws upsert-network ws1 --port=7701 --host-prefix proxy1 --path /bbb --public
	sleep 1
	-$(COSMOCTL_DASH) ws upsert-network ws1 --port=7701 --path /
	@# the commands above fail again on a run with nothing to change, so show here if the dashboard did not work
	$(COSMOCTL_DASH) ws get-network ws1

delete-cosmo-crd:  ## Delete cosmo crd.
	-kubectl get crd | grep cosmo-workspace.github.io | awk '{print $$1}' | xargs kubectl delete crd

delete-cosmo-resources:
	-kubectl delete user --all
	-kubectl delete tmpl --all
	-kubectl delete ctmpl --all

create-cosmo-resources: apply-template add-user add-workspace cg

##---------------------------------------------------------------------
##@ Execute test
##---------------------------------------------------------------------
.PHONY: run-manager-local run-dashboard-local run-local stop

run-manager-local: go
	@echo ====== $@ ======
	@#(cd ../.. && bash hack/download-certs.sh webhook-server-cert && make run QUICK_BUILD=yes)
	cd ../.. && rm -f ./cmd/controller-manager/*.tar.gz && make embed-traefik-plugins
	(sleep 8 && kubectl rollout restart deploy/traefik -n cosmo-system) &
	cd ../.. && bash hack/download-certs.sh webhook-server-cert && \
		$(GO) run ./cmd/controller-manager/main.go \
		--metrics-bind-address :8085 \
		--metrics-secure=false \
		--cert-dir . \
		--zap-log-level=$(LOGLEVEL) \
		--zap-devel=true \
		--workspace-urlbase-protocol=https \
		--workspace-urlbase-host=$(DEFAULT_URLBASE_HOST) \
		--workspace-urlbase-domain=$(DOMAIN) \
		--traefik-ingress-class=cosmo-traefik

run-dashboard-local:
	@echo ====== $@ ======
	cd ../.. && \
	$(GO) run ./cmd/dashboard/main.go \
		--zap-log-level=$(LOGLEVEL) \
		--zap-time-encoding=iso8601 \
		--cookie-domain=$(DOMAIN) \
		--cookie-session-name="$(shell kubectl get secret -n cosmo-system cosmo-auth-env -o=jsonpath={.data.COOKIE_SESSION_NAME} | base64 -d)" \
		--cookie-hashkey="$(shell kubectl get secret -n cosmo-system cosmo-auth-env -o=jsonpath={.data.COOKIE_HASHKEY} | base64 -d)" \
		--cookie-blockkey="$(shell kubectl get secret -n cosmo-system cosmo-auth-env -o=jsonpath={.data.COOKIE_BLOCKKEY} | base64 -d)" \
		--signin-url=$(DASHBOARD_URL) \
		--ldap-url=ldap://localhost:389 \
		--ldap-binddn="cn=%s,ou=users,dc=cosmows,dc=dev" \
		--insecure

run-local: kubectl ## Run test.
	-@make uninstall-cosmo
	make install-cosmo-local
	@# if session presents then attach, not presents then creat session
	@tmux -2 attach-session -d -t cosmo 2> /dev/null || { \
		# ======== create session ======== \
		tmux -2 new-session -d -s cosmo -n w-run && \
		tmux set -g mouse on && \
		tmux bind-key m if-shell "tmux show-options -g mouse | grep off" "set-option -g mouse on" "set-option -g mouse off" && \
		tmux set-window-option -g mode-keys vi && \
		# ======== create pane layout ======== \
		# +----------------------------------------------+ \
		# | 0 control-manager                            | \
		# +------------------+---------------------------+ \
		# | 1 dashboard-ui   | 2 dashboard server        | \
		# +------------------+---------------------------+ \
		# | 3                                            | \
		# +----------------------------------------------+ \
		tmux splitw -v \; splitw -v \; select-layout even-vertical \
			\; splitw -h -t 1 \
			\; resizep -t 1 -x 20% \; resizep -t 3 -x 20% && \
		# ======== run controller-manager ======== \
		tmux send-keys -t 0 'make run-manager-local 2>&1 | tee -a $${BIN_DIR}/local-manager.log' Enter && \
		# ======== run dashboard-ui ======== \
		tmux send-keys -t 1 '(cd ../.. && make run-dashboard-ui 2>&1 | tee -a $${BIN_DIR}/local-dashboard-ui.log)' Enter && \
		# ======== run dashboard ======== \
		tmux send-keys -t 2 'make run-dashboard-local 2>&1 | tee -a $${BIN_DIR}/local-dashboard.log' Enter && \
		# ======== move to pane 3 ======== \
		tmux select-pane -t 3 && \
		# ======== attach ======== \
		tmux attach-session -d -t cosmo && \
		echo end ; \
	}

stop: ## Stop test.
	-@tmux kill-session -t cosmo 2> /dev/null

logs-traefik-plugins:
	-kubectl logs deploy/traefik -n cosmo-system -c traefik -f | while read line; do echo $${line} | grep cosmo-auth; done

##---------------------------------------------------------------------
##@ Build Binary
##---------------------------------------------------------------------
GO_SRC := $(shell find ../../internal ../../pkg -type f -regex ".*\.go")
cosmoctl: bin bin/cosmoctl ## cosmoctl
bin/cosmoctl: ../../cmd/cosmoctl/main.go $(GO_SRC)
	@echo ====== $@ ======
	make -C ../../ cosmoctl
	mv ../../bin/cosmoctl bin/cosmoctl

##---------------------------------------------------------------------
##@ Download Binary
##---------------------------------------------------------------------
bin:
	mkdir -p $(BIN)

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif
GO ?= $(GOBIN)/go$(GO_VERSION)


go: $(GO) ## go
$(GO):
	go install golang.org/dl/go$(GO_VERSION)@latest
	$(GO) download


# Pinned versions, downloaded from the releases and checked with their checksums.
# Each version is kept as bin/<tool>-<version> and bin/<tool> links to it, so a new version is downloaded.
K3D_VERSION ?= v5.9.0
HELM_VERSION ?= v3.22.0
KUBECTL_VERSION ?= v1.37.3
# the chart of Argo CD, and its CLI of the appVersion of the chart
ARGOCD_CHART_VERSION ?= 10.20.4
ARGOCD_VERSION ?= v3.6.4
ARCH := $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
# retry when GitHub or the other servers refuse a download for a moment
CURL := curl -fsSL --retry 5 --retry-delay 3 --retry-all-errors

.PHONY: k3d helm kubectl argocd
k3d: bin bin/k3d-$(K3D_VERSION) ## k3d
	@ln -sfn k3d-$(K3D_VERSION) bin/k3d
bin/k3d-$(K3D_VERSION):
	@echo ====== $@ ======
	$(CURL) -o $@.download https://github.com/k3d-io/k3d/releases/download/$(K3D_VERSION)/k3d-linux-$(ARCH)
	echo "$$($(CURL) https://github.com/k3d-io/k3d/releases/download/$(K3D_VERSION)/checksums.txt | \
		awk '$$2 == "_dist/k3d-linux-$(ARCH)" {print $$1}')  $@.download" | sha256sum -c -
	chmod +x $@.download && mv $@.download $@


# the archive is kept as bin/helm-<version>.tar.gz
helm: bin bin/helm-$(HELM_VERSION) ## helm
	@ln -sfn helm-$(HELM_VERSION) bin/helm
bin/helm-$(HELM_VERSION):
	@echo ====== $@ ======
	$(CURL) -o $@.tar.gz https://get.helm.sh/helm-$(HELM_VERSION)-linux-$(ARCH).tar.gz
	echo "$$($(CURL) https://get.helm.sh/helm-$(HELM_VERSION)-linux-$(ARCH).tar.gz.sha256sum | cut -d ' ' -f 1)  $@.tar.gz" | sha256sum -c -
	tar -xzf $@.tar.gz -O linux-$(ARCH)/helm > $@.download
	chmod +x $@.download && mv $@.download $@


kubectl: bin bin/kubectl-$(KUBECTL_VERSION) ## kubectl
	@ln -sfn kubectl-$(KUBECTL_VERSION) bin/kubectl
bin/kubectl-$(KUBECTL_VERSION):
	@echo ====== $@ ======
	$(CURL) -o $@.download https://dl.k8s.io/release/$(KUBECTL_VERSION)/bin/linux/$(ARCH)/kubectl
	echo "$$($(CURL) https://dl.k8s.io/release/$(KUBECTL_VERSION)/bin/linux/$(ARCH)/kubectl.sha256)  $@.download" | sha256sum -c -
	chmod +x $@.download && mv $@.download $@

argocd: bin bin/argocd-$(ARGOCD_VERSION) ## argocd
	@ln -sfn argocd-$(ARGOCD_VERSION) bin/argocd
bin/argocd-$(ARGOCD_VERSION):
	@echo ====== $@ ======
	$(CURL) -o $@.download https://github.com/argoproj/argo-cd/releases/download/$(ARGOCD_VERSION)/argocd-linux-$(ARCH)
	echo "$$($(CURL) https://github.com/argoproj/argo-cd/releases/download/$(ARGOCD_VERSION)/cli_checksums.txt | \
		awk '$$2 == "argocd-linux-$(ARCH)" {print $$1}')  $@.download" | sha256sum -c -
	chmod +x $@.download && mv $@.download $@

##---------------------------------------------------------------------
##@ Utility
##---------------------------------------------------------------------
console: ## Activate kubeconfig for local k8s, and SSL_CERT_FILE for cosmoctl.
	@bash -rcfile <(echo ". ~/.bashrc;[ -f $(CA_BUNDLE_FILE) ] && export SSL_CERT_FILE=$(CA_BUNDLE_FILE);PS1='\[\033[01;32m\]\u@test-env\[\033[00m\]:\[\033[01;35m\]\W\[\033[00m\]$$ '")

helm-ls: ## helm list
	-@helm list -a -A

kg: ## Get k8s resources.
	-@kubectl get node --show-kind
	-@kubectl get po -A --show-kind
	-@kubectl get ing -A --show-kind
	-@kubectl get ingressroute.traefik.io -A --show-kind
	-@kubectl get middleware.traefik.io -A --show-kind
	-@kubectl get svc -A --show-kind
	-@kubectl get ep -A --show-kind
	-@kubectl get application -A --show-kind

cg: ## Get cosmo resources.
	-@cosmoctl get user -k
	-@cosmoctl get ws -A -k
	-@cosmoctl get tmpl -k
	-@cosmoctl get addon -k
