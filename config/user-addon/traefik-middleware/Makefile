SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

ROOT := $(abspath ../../..)

.PHONY: all useraddon cosmoctl kustomize
all: useraddon

# Build cosmoctl from this repository, not the one in PATH (which may be missing or of another version).
cosmoctl:
	$(MAKE) -C $(ROOT) cosmoctl

kustomize:
	$(MAKE) -C $(ROOT) kustomize

# cosmoctl runs kustomize in PATH (or kubectl kustomize), so bin/ of the root comes first in PATH.
# The file is written into bin/ of the root (ignored by git) first, so that a failure leaves it as it was.
useraddon: cosmoctl kustomize
	mkdir -p $(ROOT)/bin
	PATH=$(ROOT)/bin:$$PATH $(ROOT)/bin/cosmoctl template generate useraddon --name cosmo-username-headers \
		--desc 'Traefik middleware for user authorization. DO NOT EDIT' \
		--default --no-header -o $(ROOT)/bin/useraddon.yaml.tmp < cosmo-username-headers.yaml
	mv $(ROOT)/bin/useraddon.yaml.tmp cosmo-username-headers-addon.yaml
