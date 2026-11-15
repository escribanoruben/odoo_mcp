# Forgejo = remoto principal (origin). GitHub = espejo (github) para releases públicas.
# Copia Makefile.local.example → Makefile.local y define GITHUB_URL.

BINARY := odoo-mcp
ORIGIN_REMOTE ?= origin
GITHUB_REMOTE ?= github

# svu calcula la próxima versión desde Conventional Commits (tool de go.mod).
SVU := go tool svu

-include Makefile.local

.PHONY: help build test leaks install push mirror-github setup-github next-version release-plan release install-mcp

help:
	@echo "Objetivos:"
	@echo "  make build              Compila ./$(BINARY)"
	@echo "  make test               go test ./..."
	@echo "  make leaks              Escanea secretos en el historial (gitleaks)"
	@echo "  make install            Instala $(BINARY) en ~/.local/bin"
	@echo "  make push               Push a Forgejo (origin) y espejo GitHub"
	@echo "  make mirror-github      Sincroniza main y tags con GitHub"
	@echo "  make setup-github       Registra remoto github (GITHUB_URL=...)"
	@echo "  make next-version       Próxima semver (Conventional Commits; BUMP=patch|minor|major)"
	@echo "  make release-plan       Muestra bump y versión sin publicar"
	@echo "  make release            Publica (auto bump o VERSION= / BUMP=)"
	@echo "  make install-mcp        Registra MCP en clientes (CLIENT=cursor|all, ver docs)"

build:
	go build -o $(BINARY) .

test:
	go test ./...

leaks:
	go tool gitleaks git .

install: build
	install -d $(HOME)/.local/bin
	install -m 0755 $(BINARY) $(HOME)/.local/bin/$(BINARY)

push: test
	git push $(ORIGIN_REMOTE) HEAD
	@$(MAKE) mirror-github

mirror-github:
	@git remote get-url $(GITHUB_REMOTE) >/dev/null 2>&1 || { \
		echo "Falta remoto '$(GITHUB_REMOTE)'. Ejecuta: make setup-github GITHUB_URL=https://github.com/USER/odoo_mcp.git"; \
		exit 1; \
	}
	git push $(GITHUB_REMOTE) main
	git push $(GITHUB_REMOTE) --tags

setup-github:
	@test -n "$(GITHUB_URL)" || { echo "Uso: make setup-github GITHUB_URL=https://github.com/USER/odoo_mcp.git"; exit 1; }
	@./scripts/setup-github-remote.sh "$(GITHUB_URL)"

next-version:
	@./scripts/next-version.sh

release-plan:
	@echo "Tag actual:  $$( go tool svu current )"; \
	echo "Próxima:     $$( ./scripts/next-version.sh )"

release:
	@set -e; \
	ver="$(VERSION)"; \
	if [ -z "$$ver" ]; then ver=$$(./scripts/next-version.sh); fi; \
	echo "==> Publicando v$$ver"; \
	./scripts/release.sh "$$ver"

CLIENT ?= all
SCOPE ?= global

install-mcp:
	@CLIENT="$(CLIENT)" SCOPE="$(SCOPE)" ./scripts/install-mcp.sh
