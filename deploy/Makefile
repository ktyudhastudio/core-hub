# Dipasang otomatis ke server sebagai Makefile (lihat .github/workflows/deploy.yml).
.DEFAULT_GOAL := help
.PHONY: help ps up down restart pull logs app-logs queue-logs queue-scale queue-restart migrate cmd

help: ## Tampilkan daftar perintah
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

ps: ## Status semua container
	@docker compose ps

up: ## Jalankan semua container
	@docker compose up -d --remove-orphans

down: ## Hentikan semua container
	@docker compose down

restart: ## Restart app dan queue
	@docker compose restart app queue

pull: ## Tarik image terbaru lalu jalankan ulang
	@docker compose pull
	@docker compose up -d --remove-orphans

logs: ## Ikuti log semua container
	@docker compose logs -f --tail=100

app-logs: ## Ikuti log app
	@docker compose logs -f --tail=100 app

queue-logs: ## Ikuti log worker queue
	@docker compose logs -f --tail=100 queue

queue-scale: ## Atur jumlah worker: make queue-scale N=3
	@test -n "$(N)" || (echo "Usage: make queue-scale N=3" && exit 1)
	@docker compose up -d --no-recreate --scale queue=$(N) queue

queue-restart: ## Restart worker queue
	@docker compose restart queue

migrate: ## Jalankan migrasi
	@docker compose run --rm migrate

cmd: ## Jalankan perintah app: make cmd C="route:list"
	@test -n "$(C)" || (echo 'Usage: make cmd C="route:list"' && exit 1)
	@docker compose run --rm migrate app $(C)
