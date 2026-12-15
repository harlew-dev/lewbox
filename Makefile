# Lewbox: build, test and run from one entry point.
#
#   make            build the dashboard UI and bin/lewbox
#   make help       list every target

SHELL := /bin/bash

VERSION ?= dev
BIN ?= bin/lewbox
PORT ?= 8080
UI_DIR ?= ../ui

.DEFAULT_GOAL := build

.PHONY: help deps web build build-go run dev check test fmt docker docker-test up down e2e e2e-web e2b-compat update-ui release clean distclean

help: ## List the targets and what they do.
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.\/-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Installs the web dependencies once, and again whenever the lockfile changes.
web/node_modules/.package-lock.json: web/package.json web/package-lock.json
	npm --prefix web ci

deps: web/node_modules/.package-lock.json ## Install the dashboard UI's dependencies.

web: deps ## Build the dashboard UI into web/dist.
	npm --prefix web run build

build: web ## Build bin/lewbox with the dashboard UI embedded (default).
	@mkdir -p $(dir $(BIN))
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/lewbox

build-go: ## Build bin/lewbox from Go only; run `make web` first.
	@mkdir -p $(dir $(BIN))
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/lewbox

run: build ## Build, then serve on the port in PORT. Set LEWBOX_BOOTSTRAP_ADMIN_EMAIL and LEWBOX_BOOTSTRAP_ADMIN_PASSWORD to create the first admin.
	$(BIN) serve --port $(PORT)

dev: deps ## Run the Vite dev server on :5173, proxying /v0 to :8080. Run `make run` in another terminal.
	npm --prefix web run dev

check: deps ## Run the static checks without rewriting: gofmt -l, go vet, web typecheck and lint.
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }
	go vet ./...
	npm --prefix web run typecheck
	npm --prefix web run lint

# The race detector needs cgo and a C compiler (gcc/cc).
test: check ## Run every check: static checks, Go tests with -race, and web tests.
	go test -race ./...
	npm --prefix web test

fmt: ## Format every Go file.
	gofmt -w .

docker: ## Build the runtime image lewbox:local through Docker Compose.
	LEWBOX_VERSION=$(VERSION) LEWBOX_ADMIN_PASSWORD=unused docker compose build lewbox

docker-test: ## Build the image's test stages: Go checks and dashboard UI tests.
	LEWBOX_ADMIN_PASSWORD=unused docker compose --profile test build test web-test

up: ## Start the dashboard with Docker Compose (keeps the data volume).
	docker compose up -d --build

down: ## Stop the dashboard, keeping its data volume.
	docker compose down

e2e: ## Build lewbox:local and smoke-test the container.
	deploy/docker/e2e.sh

e2e-web: build ## Run the browser smoke tests against the built server. Installs nothing; run `npx playwright install chromium` in web/ once.
	npm --prefix web run test:e2e

e2b-compat: ## Regenerate docs/platform/reference/e2b-compatibility.md from a dev cluster of each runtime (~10 min).
	deploy/dev-cluster/e2b-compat.sh

update-ui: ## Re-vendor @harlew-dev/ui from the UI_DIR checkout and update the lockfile.
	@test -d "$(UI_DIR)" || { echo "update-ui: no UI checkout at $(UI_DIR) (set UI_DIR=...)"; exit 1; }
	npm --prefix $(UI_DIR) run build
	rm -f web/vendor/harlew-dev-ui-*.tgz
	@name=$$(cd "$(UI_DIR)" && npm pack --pack-destination "$(CURDIR)/web/vendor" | tail -n 1); \
		test -n "$$name" || { echo "update-ui: npm pack produced no tarball"; exit 1; }; \
		echo "vendored web/vendor/$$name"; \
		cd web && npm install "@harlew-dev/ui@file:vendor/$$name"

release: web ## Build the release assets (binaries, install.sh, release.json, checksums.txt) into release/. Set VERSION=vX.Y.Z.
	@[[ "$(VERSION)" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$$ ]] || { echo "release: set VERSION=vX.Y.Z (got $(VERSION))"; exit 1; }
	rm -rf release && mkdir -p release
	@for arch in amd64 arm64; do \
		echo "building release/lewbox_linux_$$arch"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o release/lewbox_linux_$$arch ./cmd/lewbox || exit 1; \
	done
	@aerolvm=$$(sed -n 's/^[[:space:]]*PinnedVersion = "\(v[^"]*\)"/\1/p' internal/aerolvm/release.go); \
		test -n "$$aerolvm" || { echo "release: no PinnedVersion in internal/aerolvm/release.go"; exit 1; }; \
		printf '{"version":"%s","aerolvm_version":"%s"}\n' "$(VERSION)" "$$aerolvm" > release/release.json
	@# The release's own install.sh installs that release unless LEWBOX_VERSION says otherwise.
	awk -v v="$(VERSION:v%=%)" '{ print } $$0 == "set -eu" { print ": \"$${LEWBOX_VERSION:=" v "}\" # this copy installs its own release" }' install.sh > release/install.sh
	grep -qF ': "$${LEWBOX_VERSION:=$(VERSION:v%=%)}"' release/install.sh || { echo "release: could not stamp install.sh"; exit 1; }
	cd release && sha256sum lewbox_linux_* install.sh > checksums.txt && cat release.json checksums.txt

clean: ## Remove bin/ and built dashboard UI files, keeping web/dist/.gitkeep.
	rm -rf bin release
	@mkdir -p web/dist
	find web/dist -mindepth 1 ! -name .gitkeep -delete

distclean: clean ## Remove bin/, the built dashboard UI and web/node_modules.
	rm -rf web/node_modules
