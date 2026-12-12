# MysteryGo Backend

**MysteryGo** — это сервис для спонтанных прогулок и открытия новых мест в городе, реализованный в формате Telegram Mini App ([@MysteryGoBot](https://t.me/MysteryGoBot)).

Идея проекта решает знакомую многим проблему: *«Куда пойти сегодня, если привычные места уже надоели?»*. Пользователь открывает мини-приложение в Telegram, задает желаемую категорию (гастрономия, активный отдых, ночная жизнь) и радиус поиска, а сервис в формате интерактивного «спина» подбирает неожиданную локацию поблизости, строит до нее маршрут и сохраняет историю впечатлений.

---

## ✨ Ключевые возможности

* **Умный подбор локаций (Spins):** генерация случайных мест с учетом выбранных категорий, дистанции и геолокации пользователя в реальном времени.
* **Геоаналитика:** расчет расстояний от текущей точки пользователя до подходящих заведений и локаций.
* **История и сторис:** фиксация выпавших маршрутов, подтверждение посещений и управление пользовательскими историями.
* **Обратная связь:** сбор отзывов и оценок о посещенных местах для улучшения качества подборки.
* **Бесшовная интеграция с Telegram:** работа внутри Telegram WebApp API и фоновая обработка событий бота.

---

## 🛠 Технологический стек

* **Язык:** Go (Golang)
* **База данных:** PostgreSQL
* **API и протоколы:** REST API (JSON), Telegram Bot API, Telegram WebApp API
* **Инфраструктура и деплой:** Render, конфигурация через `.env`, встроенная база часовых поясов (`time/tzdata`)

---

## 📂 Архитектура и структура проекта

* `main.go`, `main_tzdata.go` — точка входа, инициализация HTTP-сервера, роутинга и часовых поясов
* `api.go`, `api_history_stories.go` — REST API эндпоинты (генерация спинов, история, сторис, отзывы)
* `database.go`, `database_find.go`, `history_accept.go` — слой работы с PostgreSQL: пул соединений, фильтрация мест по параметрам, обновление статусов посещения
* `geo.go` — математика расчета расстояний по координатам и геофильтрация
* `bot.go`, `worker.go` — взаимодействие с Telegram Bot API и фоновые задачи
* `models.go`, `config.go` — доменные модели данных и загрузка конфигурации

## 🐋 Запуск через Docker (рекомендуется)

При `DEBUG=true` и тестовом токене из `.env.example` бот отключается, чтобы не конфликтовать с продом — запускается только HTTP API.

1. Скопируйте переменные окружения:
   `cp .env.example .env`
2. Запустите контейнеры:
   `docker compose up --build`

При первом старте автоматически поднимется PostgreSQL 18, создадутся таблицы из `schema.sql` и загрузятся локации из `seed.sql` (сервер будет доступен на `http://localhost:8080`).

## 💻 Ручной запуск без Docker

1. Установите **Go 1.25+** и **PostgreSQL 18**.
2. Создайте `.env` из `.env.example` и пропишите `DATABASE_URL`.
3. Выполните `migrations/schema.sql` и `migrations/seed.sql` в БД.
4. Запустите проект:
   `go mod download && go run .`

## 🔍 Тесты и проверка API

* **Thunder Client (VS Code):** 
Импортируйте готовую коллекцию запросов из файла docs/thunder-collection_MysteryGo.json

* **Unit-тесты:**
  `go test -v -cover ./...`

* **1. Healthcheck (`GET /api/health`):**
  `curl http://localhost:8080/api/health`

* **2. Тестовый спин (`POST /api/spin`):**
  `curl -X POST http://localhost:8080/api/spin -H "Content-Type: application/json" -d '{"telegram_id": 123456, "city": "kazan", "mood": "food", "budget": 2000, "company": 2, "lat": 55.7961, "lng": 49.1064, "transport": "walk", "max_travel_min": 60}'`

* **3. Подтверждение маршрута (`POST /api/history/{id}/accept`):**
  `curl -X POST http://localhost:8080/api/history/1/accept -H "Content-Type: application/json" -d '{"telegram_id": 123456}'`

* **4. Отправка отзыва (`POST /api/feedback`):**
  `curl -X POST http://localhost:8080/api/feedback -H "Content-Type: application/json" -d '{"history_id": 1, "telegram_id": 123456, "rating": 5, "comment": "Отличное место!"}'`

* **5. История пользователя (`GET /api/history`):**
  `curl "http://localhost:8080/api/history?telegram_id=123456"`


## 🔗 Связанные ресурсы
* **Telegram-бот (Live):** [@MysteryGoBot](https://t.me/MysteryGoBot)
* **Frontend (React + TypeScript):** [MysteryGo-frontend](https://github.com/Def1ks/MysteryGo-frontend)
