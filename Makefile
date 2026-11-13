# Language-native builds, coordinated from one checkout.
.DEFAULT_GOAL := help
.PHONY: help install dev-api dev-web build test lint check itest commerce-e2e
help:
	@echo "install | dev-api | dev-web | build | test | lint | check | itest | commerce-e2e"
install:
	cd apps/api && go mod download
	npm --prefix apps/web ci
dev-api:
	$(MAKE) -C apps/api run
dev-web:
	npm --prefix apps/web run dev
build:
	$(MAKE) -C apps/api build
	npm --prefix apps/web run build
test:
	$(MAKE) -C apps/api test
	npm --prefix apps/web test
lint:
	cd apps/api && go vet ./...
	npm --prefix apps/web run lint
check: lint test build
itest:
	$(MAKE) -C apps/api itest
commerce-e2e:
	$(MAKE) -C apps/api commerce-e2e
