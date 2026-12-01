# documents
# - buf          https://docs.buf.build/introduction
# - connect      https://connectrpc.com/docs/introduction
# - validate     https://github.com/bufbuild/protoc-gen-validate

# The generators are installed in ./bin with fixed versions, so that the generated code does not depend on the machine.
# Keep the versions of protoc-gen-go, protoc-gen-validate and connect the same as in ../go.mod.
BUF_VERSION ?= v1.75.0
PROTOC_GEN_GO_VERSION ?= v1.36.12
PROTOC_GEN_VALIDATE_VERSION ?= v1.3.3
CONNECT_GO_VERSION ?= v1.21.1
PROTOC_GEN_DOC_VERSION ?= v1.5.1

GOBIN = $(CURDIR)/bin
NODEBIN = node_modules/.bin
export PATH := $(GOBIN):$(NODEBIN):$(PATH)

.PHONY: all generate-go generate-ts node-modules

all: generate-go generate-ts

generate-go: $(GOBIN)/buf $(GOBIN)/protoc-gen-connect-go $(GOBIN)/protoc-gen-go $(GOBIN)/protoc-gen-doc $(GOBIN)/protoc-gen-validate
	-rm -rf ./gen
	buf generate --template buf.gen/buf.gen.go.yaml

generate-ts: $(GOBIN)/buf node-modules
	-rm -rf ../web/dashboard-ui/src/proto/gen
	# protobuf-es 2 loads the imported files at runtime, so generate validate/validate.proto too
	buf generate ./proto/dashboard-apis --include-imports --template buf.gen/buf.gen.ts.dashboard-ui.yaml

##---------------------------------------------------------------------
##@ Download Binary
##---------------------------------------------------------------------
$(GOBIN)/buf:
	GOBIN=$(GOBIN) go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)

$(GOBIN)/protoc-gen-connect-go:
	GOBIN=$(GOBIN) go install connectrpc.com/connect/cmd/protoc-gen-connect-go@$(CONNECT_GO_VERSION)

$(GOBIN)/protoc-gen-go:
	GOBIN=$(GOBIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)

$(GOBIN)/protoc-gen-validate:
	GOBIN=$(GOBIN) go install github.com/envoyproxy/protoc-gen-validate@$(PROTOC_GEN_VALIDATE_VERSION)

$(GOBIN)/protoc-gen-doc:
	GOBIN=$(GOBIN) go install github.com/pseudomuto/protoc-gen-doc/cmd/protoc-gen-doc@$(PROTOC_GEN_DOC_VERSION)

# Install protoc-gen-es from yarn.lock every time: node_modules of an earlier checkout may have an older version,
# which would generate code of another major version of protobuf-es.
node-modules:
	yarn install --frozen-lockfile
