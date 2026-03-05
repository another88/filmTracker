# 🎬 StreamWait

Веб-приложение для мониторинга и отслеживания выхода фильмов и сериалов.

## Стек технологий

- **Backend:** Go 1.23 + [Fiber](https://gofiber.io/) v2
- **Шаблонизатор:** [Templ](https://templ.guide/)
- **Интерактивность:** [HTMX](https://htmx.org/) 2.0
- **UI/UX:** Modern Dark Theme, Glassmorphism, Responsive Design
- **База данных:** PostgreSQL 16
- **Внешний API:** [TMDB](https://www.themoviedb.org/documentation/api) (The Movie Database)

## Архитектура

Проект следует принципу **Dual Response Strategy** — одна бизнес-логика, два формата ответа:

- **Web** (`/search`, `/watchlist`) — HTML через Templ + HTMX (для браузера)
- **API** (`/api/v1/search`, `/api/v1/watchlist`) — JSON (для Android / мобильного приложения)

```
Сервисный слой (бизнес-логика)
    ├── Web Handlers  → Templ HTML
    └── API Handlers  → JSON
```

## Структура проекта

```
streamwait/
├── cmd/
│   └── server/
│       └── main.go                # Точка входа, DI, маршруты
├── internal/
│   ├── config/
│   │   └── config.go              # Конфигурация из ENV
│   ├── database/
│   │   └── postgres.go            # Подключение к PostgreSQL (pgx pool)
│   ├── middleware/
│   │   └── auth.go                # AuthRequired / AuthOptional middleware
│   ├── models/
│   │   ├── movie.go               # Movie, WatchlistItem
│   │   └── user.go                # User, Session
│   ├── repository/
│   │   ├── movie_repository.go    # SQL-запросы для фильмов
│   │   ├── user_repository.go     # SQL-запросы для пользователей
│   │   └── session_repository.go  # SQL-запросы для сессий
│   ├── service/
│   │   ├── movie_service.go       # Бизнес-логика фильмов
│   │   └── auth_service.go        # Регистрация, логин, Google OAuth
│   ├── tmdb/
│   │   └── client.go              # HTTP-клиент для TMDB API
│   ├── handlers/
│   │   ├── web/
│   │   │   ├── movie.go           # Web handlers → Templ (HTML)
│   │   │   └── auth.go            # Auth web handlers (login/register/google)
│   │   └── api/
│   │       ├── movie.go           # API handlers → JSON
│   │       └── auth.go            # Auth API handlers (register/login/google)
│   └── views/
│       ├── layout.templ            # Базовый HTML layout с навбаром
│       ├── home.templ              # Главная страница с поиском
│       ├── upcoming.templ          # Раздел «Скоро выйдут» (фильмы/сериалы)
│       ├── search_results.templ    # Результаты поиска (карточки)
│       ├── watchlist.templ         # Страница списка отслеживания
│       ├── auth.templ              # Страницы логина и регистрации
│       └── components.templ        # Алерты, кнопки, фрагменты
├── static/
│   └── css/
│       └── style.css              # Стили (dark theme)
├── migrations/
│   ├── 001_init.sql               # Начальная схема БД
│   └── 002_auth.sql               # Таблицы auth (sessions, поля users)
├── docker-compose.yml             # PostgreSQL в Docker
├── Makefile                       # Команды сборки и запуска
├── .env.example                   # Шаблон переменных окружения
├── .gitignore
├── go.mod
└── README.md
```

## Быстрый старт (WSL2 / Ubuntu)

### Требования

- **Go** >= 1.23
- **Docker** и **Docker Compose** (для PostgreSQL)
- **templ** CLI

### 1. Установка зависимостей

```bash
# Установить templ CLI
go install github.com/a-h/templ/cmd/templ@latest

# Скачать Go-зависимости
cd /home/another/projects/film
go mod tidy
```

### 2. Настройка окружения

```bash
# Создать .env из шаблона
cp .env.example .env

# Отредактировать .env — указать свой TMDB API ключ и Google OAuth
# TMDB ключ: https://www.themoviedb.org/settings/api
# Google OAuth: https://console.cloud.google.com/apis/credentials
nano .env
```

### 3. Запуск PostgreSQL

```bash
docker compose up -d
```

PostgreSQL будет доступен на `localhost:5433`. Миграции применятся автоматически при первом запуске.

### 4. Генерация Templ и запуск сервера

```bash
# Сгенерировать Go-код из .templ файлов
make templ

# Запустить сервер
make dev
```

Или без Make:

```bash
templ generate
go run ./cmd/server/main.go
```

### 5. Открыть в браузере

```
http://localhost:3000
```

## Запуск локально на Windows 11

### Требования

- **Go** >= 1.23
- **Docker Desktop** (включая Docker Compose)
- **templ** CLI (должен быть доступен как команда `templ`)

### 1. Установка зависимостей

В PowerShell:

```powershell
go mod tidy
go install github.com/a-h/templ/cmd/templ@latest
```

Проверь, что `templ` доступен в PATH:

```powershell
templ version
```

Если команда не находится, добавь `%USERPROFILE%\go\bin` в переменную окружения `PATH` и перезапусти терминал.

### 2. Настройка окружения

Скопируй `.env.example` в `.env` и проверь строку подключения к БД:

```dotenv
DATABASE_URL=postgres://postgres:wer1988@localhost:5433/film?sslmode=disable
```

### 3. Запуск PostgreSQL (Docker)

Из корня проекта:

```powershell
docker compose up -d
```

PostgreSQL будет слушать `localhost:5433` (внутри контейнера `5432`). SQL миграции из папки `migrations/` применятся автоматически при первом старте контейнера.

### 4. Генерация Templ и запуск сервера

```powershell
templ generate
go run .\cmd\server\main.go
```

### 5. Открыть в браузере

```text
http://localhost:3000
```

## API Endpoints

### Web — Auth

| Метод    | URL                       | Описание                   |
|----------|---------------------------|----------------------------|
| `GET`    | `/login`                  | Страница входа             |
| `POST`   | `/login`                  | Вход (email + пароль)      |
| `GET`    | `/register`               | Страница регистрации       |
| `POST`   | `/register`               | Регистрация                |
| `GET`    | `/auth/google/callback`   | Callback Google OAuth      |
| `GET`    | `/logout`                 | Выход                      |

### Web — Фильмы (HTML/HTMX)

| Метод    | URL                | Описание                   | Auth     |
|----------|--------------------|----------------------------|----------|
| `GET`    | `/`                | Главная страница           | optional |
| `GET`    | `/upcoming`        | Скоро выйдут (6 мес.)      | optional |
| `GET`    | `/search?q=...`    | Поиск (HTMX partial)      | optional |
| `POST`   | `/watchlist/add`   | Добавить в список          | required |
| `DELETE` | `/watchlist/remove`| Удалить из списка          | required |
| `GET`    | `/watchlist`       | Страница списка            | required |

### JSON API — Auth

| Метод    | URL                          | Описание                   |
|----------|------------------------------|----------------------------|
| `POST`   | `/api/v1/auth/register`      | Регистрация                |
| `POST`   | `/api/v1/auth/login`         | Вход (email + пароль)      |
| `POST`   | `/api/v1/auth/google`        | Вход через Google (code)   |
| `GET`    | `/api/v1/auth/me`            | Текущий пользователь       |
| `POST`   | `/api/v1/auth/logout`        | Выход                      |

### JSON API — Фильмы (для Android)

| Метод    | URL                     | Описание                   | Auth     |
|----------|-------------------------|----------------------------|----------|
| `GET`    | `/api/v1/search?q=...`  | Поиск фильмов              | -        |
| `GET`    | `/api/v1/upcoming`      | Скоро выйдут (movies + tv) | -        |
| `GET`    | `/api/v1/watchlist`     | Получить список             | required |
| `POST`   | `/api/v1/watchlist`     | Добавить в список           | required |
| `DELETE` | `/api/v1/watchlist`     | Удалить из списка           | required |

`/api/v1/upcoming` поддерживает опциональные параметры:

- `movies_limit` — ограничить количество фильмов в ответе
- `tv_limit` — ограничить количество сериалов в ответе

Пример: `/api/v1/upcoming?movies_limit=5&tv_limit=5`

## Аутентификация

### Session-based (Web)

При логине сервер устанавливает HTTP-only cookie `streamwait_session` с токеном сессии (30 дней).

### Bearer Token (API/Mobile)

При логине через API возвращается `token`. Передавайте его в заголовке:

```
Authorization: Bearer <token>
```

### Google OAuth2

1. Создайте проект в [Google Cloud Console](https://console.cloud.google.com/)
2. Включите Google+ API / People API
3. Создайте OAuth 2.0 Client ID (Web application)
4. Добавьте redirect URI: `http://localhost:3000/auth/google/callback`
5. Скопируйте Client ID и Client Secret в `.env`

## Планы развития

- [x] Аутентификация и регистрация пользователей
- [x] Google OAuth2
- [x] Session-based auth (Web) + Bearer Token (API)
- [ ] Уведомления о выходе фильма/сериала
- [ ] Фильтрация и сортировка в списке
- [ ] Нативное Android-приложение (Kotlin)
- [ ] CI/CD pipeline
