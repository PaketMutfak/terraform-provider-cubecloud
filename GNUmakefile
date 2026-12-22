# Run through mise so the pinned toolchain in mise.toml is used: `mise exec -- make <target>`.

SPEC_URL := https://docs.cube.dev/api-reference/api.yaml

default: fmt lint test generate

build:
	go build -v ./...

lint:
	golangci-lint run

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s ./...

# Acceptance tests call a real tenant: they need CUBECLOUD_HOST and CUBECLOUD_API_KEY.
testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...

# Formats the examples and regenerates docs/ from the provider schema and examples/.
generate:
	terraform fmt -recursive examples/
	cd tools && go tool tfplugindocs generate --provider-dir .. --provider-name cubecloud

# Refreshes the committed copy of Cube's Platform API spec. The scheduled
# cube-api-changes workflow opens an issue when the published spec differs from it.
spec:
	curl -fsSL $(SPEC_URL) -o api/cube-platform-api.yaml

.PHONY: default build lint fmt test testacc generate spec
