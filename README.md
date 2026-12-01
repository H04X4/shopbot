# ShopBot — магазин в Telegram

**Mini App и бот для продажи товаров прямо в Telegram: каталог, корзина, заказ, оплата по реквизитам, чат с покупателем и админка. Без сайта, без эквайринга, без ежемесячных платежей.**

[![Telegram Mini App](https://img.shields.io/badge/Telegram-Mini%20App-26A5E4?logo=telegram&logoColor=white)](#)
[![Go](https://img.shields.io/badge/Go-microservices-00ADD8?logo=go&logoColor=white)](#стек)
[![React](https://img.shields.io/badge/React%2019-Vite-61DAFB?logo=react&logoColor=black)](#стек)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](#стек)
[![NATS](https://img.shields.io/badge/NATS-JetStream-27AAE1?logo=natsdotio&logoColor=white)](#стек)
[![Docker](https://img.shields.io/badge/Docker-compose-2496ED?logo=docker&logoColor=white)](#запуск)

## Что умеет

| Для покупателя | Для владельца |
|---|---|
| каталог с категориями, фото и характеристиками | админка внутри Mini App |
| корзина, количество, промокоды | товары, категории, фото, цены |
| оформление заказа и профиль доставки | заказы: подтвердить, отклонить, завершить |
| оплата по реквизитам за 15 или 30 минут | реквизиты в один клик |
| статус заказа и код получения | промокоды и скидки |
| «поделиться товаром» в чат | статистика, пользователи, настройки |
| переписка с магазином | чат заказов в Telegram-группе |

**Чат заказов.** Новый заказ приходит в отдельную тему Telegram-группы. Любой помощник отвечает покупателю прямо из темы — бот перешлёт сообщение в Mini App. Сообщения, начинающиеся с `//`, покупателю не уходят: это заметки для своих.

**Импорт товаров.** Вставьте ссылку на товар М.Видео — сервис `importer` заберёт название, фото, описание и характеристики.

## Стек

```text
backend/
  services/
    gateway     единая точка входа, Telegram initData, прокси
    catalog     товары, категории, медиа, промокоды, админы
    order       заказы, статусы, оплата, события
    bot         Telegram-бот, чат заказов, уведомления
    importer    импорт карточек с М.Видео
  pkg/          env, httpx, postgres, logger, contracts, events
webapp/         React 19 + Vite, Mini App и админка
deploy/         init.sql для Postgres
```

- У каждого сервиса своя база: `catalog`, `orders`, `bot`.
- События между сервисами — NATS JetStream, поэтому заказ не потеряется при
  перезапуске.
- Наружу открыт только `webapp` (nginx + статика), он же проксирует `/api`.
- Авторизация — подпись Telegram `initData`; токен бота не покидает сервер.

## Архитектура

```text
Telegram ──► Mini App (React) ──► nginx ──► gateway :8080
                                              │
                     ┌────────────────────────┼───────────────────────┐
                     ▼                        ▼                       ▼
                  catalog :8081           order :8082             bot :8083
                     │                        │                       │
                  catalog DB               orders DB               bot DB
                                              │
                                            NATS ──► importer :8084 ──► М.Видео
```

## Запуск

Нужны Docker Desktop (или Colima), бот от [@BotFather](https://t.me/BotFather) и
`devtunnel` для публичного HTTPS.

```bash
make env          # создаст .env со случайными паролями
# впишите BOT_TOKEN в .env
make up           # соберёт и запустит всё
make admin-link   # ссылка, открыв которую вы станете админом
```

Адрес для Telegram — через туннель:

```bash
devtunnel user login
devtunnel create myshop -a
devtunnel port create myshop -p 8000
devtunnel host myshop
```

Полученную ссылку впишите в `WEBAPP_URL`, перезапустите бота:

```bash
docker compose up -d bot
```

Затем в BotFather: `/mybots` → бот → **Bot Settings** → **Configure Mini App** →
включить и вставить `WEBAPP_URL`.

Подробная инструкция со скриншотами шагов — в [ЗАПУСК.md](ЗАПУСК.md).

## Переменные

| Переменная | Зачем |
|---|---|
| `BOT_TOKEN` | токен бота от BotFather |
| `WEBAPP_URL` | публичный HTTPS-адрес Mini App |
| `SHOP_NAME` | название магазина |
| `OWNER_SETUP_CODE` | секрет ссылки, дающей админку |
| `ADMIN_IDS` | Telegram ID владельцев |
| `ADMIN_CHAT_ID` | группа для заказов (можно задать в админке) |
| `PAYMENT_MINUTES` | время на оплату, 15 или 30 |
| `DEFAULT_REQUISITES` | реквизиты для кнопки «Отправить» |
| `POSTGRES_PASSWORD`, `INTERNAL_TOKEN` | генерируются `make env` |
| `DEV_AUTH` | только для локальной разработки, **никогда в проде** |

`.env` в git не попадает.

## Команды

```bash
make up          # запустить
make down        # остановить
make logs        # логи
make ps          # статусы
make test        # go vet + go test + typecheck
make web         # Mini App в dev-режиме
make admin-link  # ссылка на админку
```

## Безопасность

- `DEV_AUTH=false` в production: иначе любой браузер войдёт тестовым пользователем.
- Секреты — только в `.env`, он в `.gitignore`.
- Gateway проверяет подпись `initData`, остальные сервисы принимают запросы
  только с внутренним токеном.
- Реквизиты и переписка хранятся в вашей базе; платёжные данные карт не
  проходят через приложение.

## Использование

Код открыт для изучения и переиспользования. Название, тексты и оформление
принадлежат автору. Перед приёмом реальных платежей проверьте требования вашей
юрисдикции к продаже товаров и приёму оплаты.
