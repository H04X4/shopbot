.PHONY: env up down logs ps admin-link test web tunnel devtunnel

env:       ## создать .env из .env.example со случайными паролями и секретами
	@test ! -f .env || { echo "Файл .env уже есть — не трогаю. Удалите его, если хотите создать заново."; exit 1; }
	@sed -e "s|^OWNER_SETUP_CODE=.*|OWNER_SETUP_CODE=$$(openssl rand -hex 12)|" \
	     -e "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=$$(openssl rand -hex 16)|" \
	     -e "s|^INTERNAL_TOKEN=.*|INTERNAL_TOKEN=$$(openssl rand -hex 24)|" \
	     .env.example > .env
	@chmod 600 .env
	@echo "Готово: создан .env. Откройте его и впишите BOT_TOKEN (и позже WEBAPP_URL)."

up:        ## собрать и запустить всё
	@test -f .env || { echo "Нет файла .env — сначала выполните: make env"; exit 1; }
	docker compose up -d --build

down:      ## остановить
	docker compose down

logs:      ## логи всех сервисов
	docker compose logs -f --tail=100

ps:
	docker compose ps

admin-link: ## ссылка, открыв которую в Telegram, человек становится админом
	@link=$$(docker compose logs bot 2>/dev/null | grep -o 'https://t.me/[^"]*start=owner_[^"]*' | tail -1); \
	if [ -n "$$link" ]; then echo "$$link"; else echo "Ссылки нет: бот не запущен или в .env пустой OWNER_SETUP_CODE"; fi

test:      ## тесты бэкенда + проверка типов фронта
	cd backend && go vet ./pkg/... ./services/catalog/... ./services/order/... ./services/gateway/... ./services/bot/... ./services/importer/...
	cd backend && go test ./pkg/... ./services/catalog/... ./services/order/... ./services/gateway/... ./services/bot/... ./services/importer/...
	cd webapp && npm run typecheck

web:       ## Mini App в режиме разработки (http://localhost:5173, API проксируется на :8080)
	cd webapp && npm run dev

tunnel:    ## временный публичный HTTPS для Mini App (нужен cloudflared)
	cloudflared tunnel --protocol http2 --url http://localhost:$${WEBAPP_PORT:-8000}

devtunnel: ## HTTPS для Mini App через Microsoft Dev Tunnels (devtunnel user login — один раз)
	devtunnel host -p $${WEBAPP_PORT:-8000} --allow-anonymous
