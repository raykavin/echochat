SHELL := /bin/bash
LOCAL_DB := postgres://echochat:echochat-local@127.0.0.1:55433/echochat?sslmode=disable
DATABASE_URL ?= $(LOCAL_DB)
export DATABASE_URL

.PHONY: help setup start db-up db-stop dev back-run front-dev back-test front-test test integration e2e lint back-lint front-lint front-typecheck front-build back-build check
help:
	@echo 'make start       Install dependencies, start PostgreSQL and run EchoChat locally'
	@echo 'make dev         Run Go and Vite with an existing PostgreSQL database'
	@echo 'make check       Lint, unit tests, builds and Claude tooling tests'
	@echo 'make integration Run isolated Go integration tests on the local database'
	@echo 'make e2e         Run Playwright on a local test database'
	@echo 'make ai          Open Claude Code (also ai-polaris, ai-sirius, ai-vega, ai-rigel, ai-nash)'

setup:
	cd backend && go mod download
	cd frontend && bun install --frozen-lockfile

start: setup db-up
	@$(MAKE) dev

db-up:
	docker compose up -d --wait postgres

db-stop:
	docker compose stop postgres

back-build:
	cd backend && go build -o ../bin/echochat ./cmd/api

back-run:
	cd backend && ECHOCHAT_DEMO=true go run ./cmd/api

front-dev:
	cd frontend && bun run dev

dev: back-build
	@bash scripts/sh/dev.sh

back-test:
	cd backend && go test -race ./...

front-test:
	cd frontend && bun test

test: back-test front-test

integration:
	cd backend && TEST_DATABASE_URL="$${TEST_DATABASE_URL:-$(LOCAL_DB)}" go test -race -tags=integration -count=1 ./...

e2e:
	cd frontend && ECHOCHAT_DEMO=true DATABASE_URL="$${TEST_DATABASE_URL:-$(LOCAL_DB)}" bun run e2e

back-lint:
	cd backend && test -z "$$(gofmt -l .)" && go vet ./...

front-lint:
	cd frontend && bun run lint

front-typecheck:
	cd frontend && bun run typecheck

front-build:
	cd frontend && bun run build

lint: back-lint front-lint front-typecheck
check: lint test back-build front-build ai-test

.PHONY: ai ai-polaris ai-sirius ai-vega ai-nash ai-rigel ai-prepare-react ai-test ai-test-cli
ai:
	@claude --model sonnet --advisor opus

ai-polaris ai-sirius ai-vega ai-rigel ai-nash:
	@sh scripts/sh/ai-session.sh $(@:ai-%=%)

ai-prepare-react:
	@PKG_MANAGER=bun node .claude/hooks/prepare-react-worktree.cjs --here

ai-test:
	@node --test .claude/tests/*.cjs

ai-test-cli:
	@node --test .claude/tests/cli/smoke.cjs
