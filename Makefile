# Push/pull folder postman/ ke/dari workspace Postman ktyudhadmc (binding di .postman/resources.yaml).

-include .postman/.env

.DEFAULT_GOAL := help
.PHONY: help dev air-install serve queue build test vet fmt check routes migrate migrate-status migrate-fresh seed key command job migration postman-login postman-lint postman-push postman-diff postman-pull postman-check-clean

LARAVEL ?= go run .

help: ## make help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'

dev: ## make dev
	@$(shell go env GOPATH)/bin/air

air-install: ## make air-install
	@go install github.com/air-verse/air@latest

serve: ## make serve
	@$(LARAVEL) serve

queue: ## make queue
	@$(LARAVEL) queue:work --queue=whatsapp,default

build: ## make build
	@go build ./... && npm run build

test: ## make test
	@go test ./...

vet: ## make vet
	@go vet ./...

fmt: ## make fmt
	@gofmt -w .

check: fmt vet test ## make check

routes: ## make routes
	@$(LARAVEL) route:list

migrate: ## make migrate
	@$(LARAVEL) migrate

migrate-status: ## make migrate-status
	@$(LARAVEL) migrate:status

migrate-fresh: ## make migrate-fresh
	@read -p "This DROPS every table in the database. Continue? [y/N] " ans; \
	if [ "$$ans" = "y" ] || [ "$$ans" = "Y" ]; then $(LARAVEL) migrate:fresh --seed; else echo "Cancelled."; fi

seed: ## make seed SEEDER=database
	@$(LARAVEL) db:seed $(SEEDER)

key: ## make key
	@$(LARAVEL) key:generate

command: ## make command NAME=PrunePosts
	@test -n "$(NAME)" || (echo "Usage: make command NAME=PrunePosts" && exit 1)
	@$(LARAVEL) make:command $(NAME)

job: ## make job NAME=SendReport
	@test -n "$(NAME)" || (echo "Usage: make job NAME=SendReport" && exit 1)
	@$(LARAVEL) make:job $(NAME)

migration: ## make migration NAME=create_posts_table
	@test -n "$(NAME)" || (echo "Usage: make migration NAME=create_posts_table" && exit 1)
	@$(LARAVEL) make:migration $(NAME)

postman-login:
	@if [ -z "$(POSTMAN_API_KEY)" ]; then echo "Isi POSTMAN_API_KEY di .postman/.env dulu."; exit 1; fi
	@postman login --with-api-key "$(POSTMAN_API_KEY)" > /dev/null
	@postman whoami

postman-lint: ## make postman-lint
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
