# MysteryGo Backend

Серверная часть сервиса **MysteryGo** ([Telegram Mini App @MysteryGoBot](https://t.me)) — приложения для генерации случайных интересных локаций, построения маршрутов и сбора обратной связи от пользователей.

Бэкенд отвечает за бизнес-логику подбора мест (спинов), фильтрацию по геолокации и категориям, управление историей посещений, работу с пользовательскими сторис и фоновую обработку задач.

---

## 🛠 Технологический стек

* **Язык:** Go (Golang)
* **База данных:** PostgreSQL
* **API и интеграции:** REST API (JSON), Telegram Bot API, Telegram WebApp API
* **Конфигурация и деплой:** Render, переменные окружения (`.env`), встроенная база часовых поясов (`time/tzdata`)

---

## 📂 Структура проекта

* `main.go`, `main_tzdata.go` — точка входа, инициализация сервера, роутинга и таймзон
* `api.go`, `api_history_stories.go` — HTTP-хендлеры REST API (подбор мест, история, сторис, отзывы)
* `database.go`, `database_find.go`, `history_accept.go` — подключение к PostgreSQL, выборка и фильтрация локаций, обновление истории
* `geo.go` — расчет расстояний и работа с координатами пользователя
* `bot.go`, `worker.go` — интеграция с Telegram Bot API и фоновые воркеры
* `models.go`, `config.go` — структуры данных и загрузка конфигурации

---

## 🚀 Локальный запуск

### 1. Клонирование репозитория
```bash
git clone https://github.com/Def1ks/MysteryGo-backend
cd MysteryGo-backend
```

### 2. Настройка переменных окружения
Создайте файл `.env` на основе `.env.example` и укажите свои параметры подключения к PostgreSQL и токен бота:
```bash
cp .env.example .env
```

### 3. Установка зависимостей и запуск
```bash
go mod download
go run .
```

---

## 🔗 Связанные ресурсы
* **Telegram-бот (Live):** [@MysteryGoBot](https://t.me)
* **Frontend (React + TypeScript):** [MysteryGo-frontend](https://github.com)
