package_name := sonargo
sdk_dir := sonar
cli_dirs := ./cmd/... ./internal/...
endpoint := http://127.0.0.1:9000
enterprise_endpoint := http://127.0.0.1:9001
username := admin
password := admin
# renovate: datasource=docker depName=docker.io/library/sonarqube versioning=docker
sonarqube_version := 26.12.0.136340-community
# renovate: datasource=docker depName=docker.io/library/sonarqube versioning=docker
sonarqube_enterprise_version := 2026.5.6-enterprise

# Versions of the Go tools installed on demand by the targets below.
# Kept as annotated variables so Renovate bumps them (see renovate.json customManagers).
# renovate: datasource=go depName=gotest.tools/gotestsum
gotestsum_version := v1.13.0
# renovate: datasource=go depName=github.com/onsi/ginkgo/v2
ginkgo_version := v2.35.0
# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
golangci_lint_version := v2.15.0
# renovate: datasource=go depName=golang.org/x/vuln
govulncheck_version := v1.10.0

# The ginkgo CLI must match the ginkgo library in go.mod, so reinstall it whenever the versions differ.
ensure_ginkgo = [ "$$(ginkgo version 2>/dev/null)" = "Ginkgo Version $(ginkgo_version:v%=%)" ] || { echo "Installing ginkgo $(ginkgo_version)..."; go install github.com/onsi/ginkgo/v2/ginkgo@$(ginkgo_version); }

version := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
build_time := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# target can be: all (default), sdk, cli
target := all

# Compute the lint/test paths based on target
ifeq ($(target),sdk)
  target_paths := ./${sdk_dir}/...
else ifeq ($(target),cli)
  target_paths := ${cli_dirs}
else
  target_paths := ./${sdk_dir}/... ${cli_dirs}
endif

# Automatically detect container engine (docker or podman)
ifeq ($(shell command -v docker 2>/dev/null),)
  ifeq ($(shell command -v podman 2>/dev/null),)
    $(error Neither docker nor podman is installed. Please install one of them.)
  endif
  container_engine := podman
else
  container_engine := docker
endif

.PHONY: setup.sonar setup.sonar.enterprise test lint vuln coverage api api.enterprise build docs-generate docs docs-serve

# Run all unit tests (use target=sdk|cli|all to filter)
test:
	@command -v gotestsum >/dev/null 2>&1 || { echo "Installing gotestsum..."; go install gotest.tools/gotestsum@$(gotestsum_version); }
	@mkdir -p codequality
	CGO_ENABLED=1 gotestsum --junitfile codequality/unit-tests.xml --format-icons octicons -- -race ${target_paths}

# Run tests with coverage report (use target=sdk|cli|all to filter)
coverage:
	@command -v gotestsum >/dev/null 2>&1 || { echo "Installing gotestsum..."; go install gotest.tools/gotestsum@$(gotestsum_version); }
	@mkdir -p codequality
	gotestsum --junitfile codequality/unit-tests.xml --format-icons octicons -- -coverprofile=codequality/coverage.out -covermode=atomic ${target_paths}
	@echo "Coverage report generated: codequality/coverage.html"

# Run integration tests
e2e: setup.sonar
	@$(ensure_ginkgo)
	SONAR_TOKEN= SONAR_URL=${endpoint} SONAR_USERNAME=${username} SONAR_PASSWORD=${password} ginkgo -r integration_testing

# Run enterprise edition integration tests
e2e.enterprise: setup.sonar.enterprise
	@$(ensure_ginkgo)
	SONAR_TOKEN= SONAR_URL=${enterprise_endpoint} SONAR_USERNAME=${username} SONAR_PASSWORD=${password} ginkgo -r integration_testing

# Build the CLI binary to ./bin/sonar-cli.
# Version defaults to the latest git tag/commit. Override with: make build version=1.2.3
# Build time is stamped automatically at build time.
build:
	go build -o bin/sonar-cli -ldflags "-X github.com/boxboxjason/sonarqube-client-go/v2/internal/cli.version=$(version) -X github.com/boxboxjason/sonarqube-client-go/v2/internal/cli.buildTime=$(build_time)" ./cmd/sonar-cli

# Regenerate the documentation pages derived from the code (docs/content/docs/services.md).
# `make test` fails when the committed page is stale.
docs-generate:
	UPDATE_DOCS=1 go test ./internal/cli -run '^TestServicesReference$$' -count=1

# Build the documentation site into docs/public (needs the extended Hugo, see CONTRIBUTING.md).
docs: docs-generate
	@command -v hugo >/dev/null 2>&1 || { echo "hugo (extended) is required, see https://gohugo.io/installation/"; exit 1; }
	hugo --source docs --gc --minify

# Serve the documentation site with live reload.
docs-serve:
	@command -v hugo >/dev/null 2>&1 || { echo "hugo (extended) is required, see https://gohugo.io/installation/"; exit 1; }
	hugo server --source docs

# Generate changelog using git-cliff
changelog:
	@command -v git-cliff >/dev/null 2>&1 || { echo "Please install git-cliff: https://github.com/orhun/git-cliff/releases"; exit 1; }
	git-cliff -c cliff.toml -o CHANGELOG.md

# Verify changelog is up-to-date (CI-friendly)
changelog-check:
	@command -v git-cliff >/dev/null 2>&1 || { echo "Please install git-cliff: https://github.com/orhun/git-cliff/releases"; exit 1; }
	@git-cliff -c cliff.toml -o /tmp/CHANGELOG.md
	@if [ ! -f CHANGELOG.md ]; then \
		echo "CHANGELOG.md does not exist, generating one with 'make changelog'"; \
		rm -f /tmp/CHANGELOG.md; \
		exit 1; \
	fi
	@if ! cmp -s CHANGELOG.md /tmp/CHANGELOG.md; then \
		echo "CHANGELOG.md is out of date. Run 'make changelog' and commit the changes."; \
		rm -f /tmp/CHANGELOG.md; \
		exit 1; \
	else \
		echo "CHANGELOG.md is up to date."; \
		rm -f /tmp/CHANGELOG.md; \
	fi

# Run golangci-lint (use target=sdk|cli|all to filter)
lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Installing golangci-lint..."; go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(golangci_lint_version); }
	@mkdir -p codequality
	golangci-lint run ${target_paths}

# Scan dependencies and stdlib for known vulnerabilities (govulncheck).
vuln:
	@command -v govulncheck >/dev/null 2>&1 || { echo "Installing govulncheck..."; go install golang.org/x/vuln/cmd/govulncheck@$(govulncheck_version); }
	govulncheck ./...

# Fetch SonarQube community edition API specification
api: setup.sonar
	@command -v curl >/dev/null 2>&1 || { echo "curl is required but not installed. Please install curl."; exit 1; }
	@mkdir -p assets
	@echo "Fetching SonarQube API v1 specification from ${endpoint}/api/webservices/list..."
	curl -u ${username}:${password} "${endpoint}/api/webservices/list?include_internals=true" -o ./assets/api.json
	@echo "Fetching SonarQube API v2 specification from ${endpoint}/api/v2/api-docs..."
	curl -u ${username}:${password} "${endpoint}/api/v2/api-docs" -o ./assets/api.v2.json
	@echo "API specification saved to ./assets/api.json and ./assets/api.v2.json"

# Fetch SonarQube enterprise edition API specification
# Requires a running SonarQube Enterprise Edition instance at enterprise_endpoint.
# Override the endpoint with: make api.enterprise enterprise_endpoint=http://my-sonarqube:9000
api.enterprise: setup.sonar.enterprise
	@command -v curl >/dev/null 2>&1 || { echo "curl is required but not installed. Please install curl."; exit 1; }
	@mkdir -p assets
	@echo "Fetching SonarQube Enterprise API v1 specification from ${enterprise_endpoint}/api/webservices/list..."
	curl -u ${username}:${password} "${enterprise_endpoint}/api/webservices/list?include_internals=true" -o ./assets/api.enterprise.json
	@echo "Fetching SonarQube Enterprise API v2 specification from ${enterprise_endpoint}/api/v2/api-docs..."
	curl -u ${username}:${password} "${enterprise_endpoint}/api/v2/api-docs" -o ./assets/api.enterprise.v2.json
	@echo "Enterprise API specification saved to ./assets/api.enterprise.json and ./assets/api.enterprise.v2.json"


# Setup SonarQube instance for integration testing
# If SonarQube API is already reachable, skip setup
# Else use container engine to start a SonarQube instance with a port mapping
setup.sonar:
	@command -v curl >/dev/null 2>&1 || { echo "curl is required but not installed. Please install curl."; exit 1; }
	@if curl -s -u ${username}:${password} ${endpoint}/api/system/health | grep -q "GREEN"; then \
		echo "SonarQube API is reachable at ${endpoint}/api. Skipping setup."; \
	else \
		if [ -n "$$GITHUB_ACTIONS" ] || [ -n "$$CI" ]; then \
			echo "Detected CI environment; not starting container. Waiting for SonarQube at ${endpoint}/api..."; \
		else \
			echo "Starting SonarQube instance using ${container_engine}..."; \
			${container_engine} run -d --name sonargo-sonarqube -p 9000:9000 docker.io/library/sonarqube:${sonarqube_version}; \
			echo "Waiting for SonarQube to be ready..."; \
		fi; \
		until curl -s -u ${username}:${password} ${endpoint}/api/system/health | grep -q "GREEN"; do \
			printf "."; \
			sleep 5; \
		done; \
		echo "\nSonarQube is ready at ${endpoint}."; \
	fi

# Setup SonarQube Enterprise Edition instance for integration testing.
# Runs the Enterprise Edition Docker image, which exposes enterprise-only API
# surface without a license (most endpoints work unlicensed; analysis and a
# few license-gated operations do not). If SONAR_LICENSE is set, it is
# applied on top so license-dependent tests can run too; this is optional.
# Override the endpoint with: make setup.sonar.enterprise enterprise_endpoint=http://my-sonarqube:9000
setup.sonar.enterprise:
	@command -v curl >/dev/null 2>&1 || { echo "curl is required but not installed. Please install curl."; exit 1; }
	@if curl -s -u ${username}:${password} ${enterprise_endpoint}/api/system/health | grep -q "GREEN"; then \
		echo "SonarQube Enterprise API is reachable at ${enterprise_endpoint}/api. Skipping setup."; \
	else \
		if [ -n "$$GITHUB_ACTIONS" ] || [ -n "$$CI" ]; then \
			echo "Detected CI environment; not starting container. Waiting for SonarQube Enterprise at ${enterprise_endpoint}/api..."; \
		else \
			echo "Starting SonarQube Enterprise instance using ${container_engine}..."; \
			${container_engine} run -d --name sonargo-sonarqube-enterprise -p 9001:9000 docker.io/library/sonarqube:${sonarqube_enterprise_version}; \
			echo "Waiting for SonarQube Enterprise to be ready..."; \
		fi; \
		until curl -s -u ${username}:${password} ${enterprise_endpoint}/api/system/health | grep -q "GREEN"; do \
			printf "."; \
			sleep 5; \
		done; \
		echo "\nSonarQube Enterprise is ready at ${enterprise_endpoint}."; \
	fi
	@if [ -n "$$SONAR_LICENSE" ]; then \
		echo "SONAR_LICENSE is set; activating license on ${enterprise_endpoint}..."; \
		curl -s -u ${username}:${password} -X POST --data-urlencode "license=$$SONAR_LICENSE" \
			"${enterprise_endpoint}/api/editions/set_license" -o /dev/null -w "set_license responded with HTTP %{http_code}\n"; \
	else \
		echo "SONAR_LICENSE not set; running unlicensed. License-gated tests will be skipped."; \
	fi

# Teardown SonarQube instance
teardown.sonar:
	@if ${container_engine} ps -a --format '{{.Names}}' | grep -w sonargo-sonarqube >/dev/null 2>&1; then \
		echo "Stopping SonarQube instance..."; \
		${container_engine} rm -f sonargo-sonarqube >/dev/null 2>&1 || echo "Failed to remove SonarQube container."; \
		echo "SonarQube instance stopped."; \
	else \
		echo "No SonarQube container 'sonargo-sonarqube' found. Nothing to teardown."; \
	fi

# Teardown SonarQube Enterprise Edition instance
teardown.sonar.enterprise:
	@if ${container_engine} ps -a --format '{{.Names}}' | grep -w sonargo-sonarqube-enterprise >/dev/null 2>&1; then \
		echo "Stopping SonarQube Enterprise instance..."; \
		${container_engine} rm -f sonargo-sonarqube-enterprise >/dev/null 2>&1 || echo "Failed to remove SonarQube Enterprise container."; \
		echo "SonarQube Enterprise instance stopped."; \
	else \
		echo "No SonarQube Enterprise container 'sonargo-sonarqube-enterprise' found. Nothing to teardown."; \
	fi
