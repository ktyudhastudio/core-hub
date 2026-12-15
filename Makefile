.DEFAULT_GOAL := help
.PHONY: help dev air-install serve queue build test vet fmt check routes migrate migrate-status migrate-fresh seed key command job migration postman-lint postman-diff postman-push

LARAVEL ?= go run .

help: ## make help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'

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



postman-lint: ## make postman-lint
	@postman workspace lint

postman-diff: ## make postman-diff
	@postman workspace diff

postman-push: ## make postman-push
	@postman workspace push --yes
