.PHONY: run build migrate migrate-down lint fmt test test-e2e

GOLANGCI_LINT_VERSION ?= v2.11.3
GOLANGCI_LINT_DOCKER = docker run --rm \
	-v $(CURDIR):/app \
	-w /app \
	golangci/golangci-lint:$(GOLANGCI_LINT_VERSION)

NUM_CPU := $(shell getconf _NPROCESSORS_ONLN)

run:
	go run ./cmd/bot/main.go

build:
	go build -o bin/shuggabuddy ./cmd/bot/main.go

migrate:
	goose -dir migrations postgres "$$DATABASE_URL" up

migrate-down:
	goose -dir migrations postgres "$$DATABASE_URL" down

lint:
	$(GOLANGCI_LINT_DOCKER) golangci-lint run ./...

fmt:
	$(GOLANGCI_LINT_DOCKER) golangci-lint fmt ./...

test:
	go test -p $(NUM_CPU) -v -race ./...

test-e2e:
	DOCKER_HOST="$${DOCKER_HOST:-$$(docker context inspect --format '{{.Endpoints.docker.Host}}')}" \
	TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE="$${TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE:-/var/run/docker.sock}" \
	go test -v -tags e2e -count=1 ./tests/e2e/...

OPENSPEC = OPENSPEC_TELEMETRY=0 npx -y @fission-ai/openspec@1.13.0
SPECCTL = go run ./tools/specctl
SPEC_BASE ?= origin/main

.PHONY: spec-new spec-status spec-cover spec-check spec-archive spec-merge-check pre-push install-hooks

spec-new:
	@test -n "$(name)" || { echo "make spec-new name=<change-id>"; exit 1; }
	$(OPENSPEC) new change "$(name)"

spec-status:
	$(SPECCTL) report
	$(OPENSPEC) list

spec-cover:
	@test -n "$(cap)" || { echo "make spec-cover cap=<capability>"; exit 1; }
	$(SPECCTL) cover --cap "$(cap)"

spec-check:
	$(OPENSPEC) validate --all --strict --no-interactive
	$(SPECCTL) verify
	$(SPECCTL) drift --base "$(SPEC_BASE)"
	$(SPECCTL) coverage --base "$(SPEC_BASE)"
	$(SPECCTL) orphan

spec-archive:
	@test -n "$(name)" || { echo "make spec-archive name=<change-id>"; exit 1; }
	$(OPENSPEC) archive "$(name)" -y
	$(MAKE) spec-check

spec-merge-check: spec-check
	$(SPECCTL) ready

pre-push: spec-check lint test test-e2e build

install-hooks:
	@hooks=$$(git config --get core.hooksPath || true); \
	if [ "$$hooks" != .githooks ] && { [ -n "$$hooks" ] || [ -e "$$(git rev-parse --git-path hooks/pre-push)" ]; }; then \
		echo "Уже настроены Git-хуки. Подключите .githooks/pre-push вручную."; exit 1; \
	fi
	git config --local core.hooksPath .githooks
