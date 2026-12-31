# Push/pull folder postman/ ke/dari workspace Postman ktyudhadmc (binding di .postman/resources.yaml).

-include .postman/.env

.DEFAULT_GOAL := help
.PHONY: help dev air-install serve queue build test vet fmt check routes migrate migrate-status migrate-fresh seed key command job migration docker-up docker-deploy docker-down docker-logs docker-queue-status docker-queue-logs docker-queue-scale docker-queue-restart postman-login postman-lint postman-push postman-diff postman-pull postman-check-clean release-stage release-prod release-remove releases

LARAVEL ?= go run .

##@ Bantuan

help: ## Tampilkan daftar perintah
	@awk 'BEGIN {FS = ":.*?## "} /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} /^[a-zA-Z_-]+:.*?## / {printf "  %-22s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Development

dev: ## Jalankan dengan live reload (air)
	@$(shell go env GOPATH)/bin/air

air-install: ## Pasang air
	@go install github.com/air-verse/air@latest

serve: ## Jalankan HTTP server
	@$(LARAVEL) serve

queue: ## Jalankan queue worker (whatsapp, default)
	@$(LARAVEL) queue:work --queue=whatsapp,default

routes: ## Daftar route
	@$(LARAVEL) route:list

key: ## Generate APP_KEY
	@$(LARAVEL) key:generate

##@ Quality

build: ## Build Go dan aset frontend
	@go build ./... && npm run build

test: ## Jalankan test
	@go test ./...

vet: ## go vet
	@go vet ./...

fmt: ## gofmt
	@gofmt -w .

check: fmt vet test ## fmt + vet + test

##@ Database

migrate: ## Jalankan migrasi
	@$(LARAVEL) migrate

migrate-status: ## Status migrasi
	@$(LARAVEL) migrate:status

migrate-fresh: ## Drop semua tabel + migrasi + seed (ada konfirmasi)
	@read -p "This DROPS every table in the database. Continue? [y/N] " ans; \
	if [ "$$ans" = "y" ] || [ "$$ans" = "Y" ]; then $(LARAVEL) migrate:fresh --seed; else echo "Cancelled."; fi

seed: ## Jalankan seeder: make seed SEEDER=database
	@$(LARAVEL) db:seed $(SEEDER)

##@ Generator

command: ## Buat command: make command NAME=PrunePosts
	@test -n "$(NAME)" || (echo "Usage: make command NAME=PrunePosts" && exit 1)
	@$(LARAVEL) make:command $(NAME)

job: ## Buat job: make job NAME=SendReport
	@test -n "$(NAME)" || (echo "Usage: make job NAME=SendReport" && exit 1)
	@$(LARAVEL) make:job $(NAME)

migration: ## Buat migrasi: make migration NAME=create_posts_table
	@test -n "$(NAME)" || (echo "Usage: make migration NAME=create_posts_table" && exit 1)
	@$(LARAVEL) make:migration $(NAME)

##@ Release

release-stage: ## Release to stage from origin/develop: make release-stage VERSION=v0.1.0-rc.1
	@$(call release,stage,develop,^v[0-9]+\.[0-9]+\.[0-9]+-rc\.[0-9]+$$,v0.1.0-rc.1,--prerelease)

release-prod: ## Release to production from origin/main: make release-prod VERSION=v0.1.0
	@$(call release,production,main,^v[0-9]+\.[0-9]+\.[0-9]+$$,v0.1.0,--latest)

release-remove: ## Cancel and delete a release and its tag: make release-remove VERSION=v0.1.0-rc.1
	@test -n "$(VERSION)" || { echo "Usage: make release-remove VERSION=v0.1.0-rc.1"; exit 1; }
	@gh release view "$(VERSION)" --json tagName,isPrerelease,publishedAt >/dev/null || exit 1; \
	echo ""; \
	echo "  Remove release $(VERSION)"; \
	echo "  This cancels its running deployment and deletes the release and tag."; \
	echo "  Anything already deployed stays on the server."; \
	echo ""; \
	printf "Remove it? [y/N] "; read ans; \
	[ "$$ans" = y ] || [ "$$ans" = Y ] || { echo "Kept $(VERSION). Nothing changed."; exit 0; }; \
	for id in $$(gh run list --workflow cd.yml --branch "$(VERSION)" --json databaseId,status --jq '.[] | select(.status != "completed") | .databaseId'); do \
		gh run cancel $$id; \
	done; \
	gh release delete "$(VERSION)" --cleanup-tag --yes && { git tag -d "$(VERSION)" >/dev/null 2>&1 || true; } && echo "Removed $(VERSION)."

releases: ## List recent releases
	@gh release list --limit 10

# $(1) environment, $(2) branch, $(3) version pattern, $(4) example, $(5) gh flag
define release
echo "$(VERSION)" | grep -Eq '$(3)' || { echo "Usage: make $@ VERSION=$(4)"; exit 1; }; \
git fetch -q origin $(2) || exit 1; \
echo ""; \
echo "  Release $(VERSION) to $(1)"; \
echo "  From origin/$(2): $$(git log -1 --format='%h %s' origin/$(2))"; \
echo ""; \
printf "Ready to ship? [y/N] "; read ans; \
[ "$$ans" = y ] || [ "$$ans" = Y ] || { echo "No problem, nothing was released."; exit 0; }; \
gh release create "$(VERSION)" --target "$$(git rev-parse origin/$(2))" --generate-notes $(5) && \
echo "Deploying to $(1). Follow it with: gh run watch"
endef

##@ Docker

docker-up: ## Build lokal dan jalankan container (background)
	@docker compose build app
	@docker compose up -d

docker-deploy: ## Tarik image terbaru dari GHCR dan jalankan ulang
	@docker compose pull
	@docker compose up -d --remove-orphans

docker-down: ## Hentikan container
	@docker compose down

docker-logs: ## Ikuti log semua container
	@docker compose logs -f

docker-queue-status: ## Lihat status worker queue
	@docker compose ps queue

docker-queue-logs: ## Ikuti log worker queue
	@docker compose logs -f queue

docker-queue-scale: ## Tambah/kurangi worker: make docker-queue-scale N=3
	@test -n "$(N)" || (echo "Usage: make docker-queue-scale N=3" && exit 1)
	@docker compose up -d --no-recreate --scale queue=$(N) queue

docker-queue-restart: ## Restart worker queue
	@docker compose restart queue

##@ Postman

postman-login:
	@if [ -z "$(POSTMAN_API_KEY)" ]; then echo "Isi POSTMAN_API_KEY di .postman/.env dulu."; exit 1; fi
	@postman login --with-api-key "$(POSTMAN_API_KEY)" > /dev/null
	@postman whoami

postman-lint: ## Lint workspace Postman
	@postman workspace lint

postman-push: postman-login ## Push ke workspace ktyudhadmc
	@postman workspace push --yes

postman-diff: postman-login ## Preview selisih lokal vs workspace ktyudhadmc (read-only)
	@postman workspace diff

# Pull menimpa file lokal, jadi ditolak kalau postman/ masih punya perubahan yang belum di-commit.
postman-check-clean:
	@if [ -n "$$(git status --porcelain -- postman)" ]; then \
		echo "postman/ punya perubahan yang belum di-commit. Commit atau stash dulu sebelum pull."; \
		git status --short -- postman; \
		exit 1; \
	fi

postman-pull: postman-check-clean postman-login ## Pull dari workspace ktyudhadmc (ada konfirmasi)
	@postman workspace diff
	@postman workspace pull
