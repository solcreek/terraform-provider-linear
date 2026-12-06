TOFU ?= $(shell which tofu)
BINARY := terraform-provider-linear

.PHONY: build test testacc-tofu testacc-live schema check install-local clean

build:
	go build -o $(BINARY) .

test:
	go vet ./...
	go test -v ./internal/linear/... ./internal/fake/...

testacc-tofu:
	TF_ACC=1 \
	TF_ACC_TERRAFORM_PATH="$(TOFU)" \
	TF_ACC_PROVIDER_HOST=registry.opentofu.org \
	TF_ACC_PROVIDER_NAMESPACE=solcreek \
	go test -v -count=1 ./internal/provider/...

testacc-live:
	LINEAR_LIVE_ACC=1 \
	TF_ACC=1 \
	TF_ACC_TERRAFORM_PATH="$(TOFU)" \
	TF_ACC_PROVIDER_HOST=registry.opentofu.org \
	TF_ACC_PROVIDER_NAMESPACE=solcreek \
	go test -v -count=1 -run TestAccLiveBusinessWorkspace ./internal/provider/...

schema:
	@if [ -f ../linear-cli/graphql/schema.graphql ]; then \
		cp ../linear-cli/graphql/schema.graphql graphql/schema.graphql; \
		echo "Synced graphql/schema.graphql from ../linear-cli"; \
	else \
		echo "../linear-cli/graphql/schema.graphql not found"; \
		exit 1; \
	fi
	go test -v -run TestDocumentsMatchLinearSchema ./internal/linear/...

check:
	go vet ./...
	goreleaser check

install-local: build
	@echo "Built $(PWD)/$(BINARY)"
	@echo ""
	@echo "Add this to ~/.tofurc to test locally with OpenTofu:"
	@echo 'provider_installation {'
	@echo '  dev_overrides {'
	@echo '    "registry.opentofu.org/solcreek/linear" = "$(PWD)"'
	@echo '  }'
	@echo '  direct {}'
	@echo '}'

clean:
	rm -f $(BINARY)
