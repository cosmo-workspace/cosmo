SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

ROOT := $(abspath ../../../..)

.PHONY: all template cosmoctl kustomize
all: template

# Build cosmoctl from this repository, not the one in PATH (which may be missing or of another version).
cosmoctl:
	$(MAKE) -C $(ROOT) cosmoctl

kustomize:
	$(MAKE) -C $(ROOT) kustomize

# The names of the resources are not prefixed (no --user-prefix): the name of the ClusterRoleBinding already has {{USER_NAME}}.
# cosmoctl runs kustomize in PATH (or kubectl kustomize), so bin/ of the root comes first in PATH.
# The file is written into bin/ of the root (ignored by git) first, so that a failure leaves it as it was.
template: cosmoctl kustomize
	mkdir -p $(ROOT)/bin
	$(ROOT)/bin/kustomize build kubernetes | PATH=$(ROOT)/bin:$$PATH $(ROOT)/bin/cosmoctl template generate useraddon \
		--name gryffindor-serviceaccount \
		--userroles=gryffindor,gryffindor-admin \
		--cluster-scope \
		--required-useraddons resource-limitter \
		--no-header -o $(ROOT)/bin/iamserviceaccount-addon.yaml.tmp
	mv $(ROOT)/bin/iamserviceaccount-addon.yaml.tmp addon.yaml
