# Forgejo = remoto principal (origin). GitHub = espejo: lo replica el push mirror
# de Forgejo en cada push (commits y tags incluidos). No hace falta remoto github.

BINARY := odoo-mcp
ORIGIN_REMOTE ?= origin

# svu calcula la próxima versión desde Conventional Commits (tool de go.mod).
SVU := go tool svu

-include Makefile.local

.PHONY: help build test leaks install push next-version release-plan release

help:
	@echo "Objetivos:"
	@echo "  make build              Compila ./$(BINARY)"
	@echo "  make test               go test ./..."
	@echo "  make leaks              Escanea secretos en el historial (gitleaks)"
	@echo "  make install            (dev) instala $(BINARY) en ~/.local/bin"
	@echo "  ./scripts/install-binary.sh   (usuarios) baja el binario de GitHub Releases"
	@echo "  make push               Push a Forgejo (origin); el mirror replica a GitHub"
	@echo "  make next-version       Próxima semver (Conventional Commits; BUMP=patch|minor|major)"
	@echo "  make release-plan       Muestra bump y versión sin publicar"
	@echo "  make release            Publica (auto bump o VERSION= / BUMP=)"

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
