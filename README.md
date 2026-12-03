# ARVision — Архивное портфолио веб-разработки (2000–2017)

Веб-приложение архивного портфолио [arvision.ru](https://arvision.ru) (проекты, сайты, интернет-магазины и порталы за 2000–2017 годы), перенесённое со старого стека PHP + MySQL на Go + SQLite с сохранением оригинального интерфейса, URL-структуры и SEO-ссылок.

Проект также служит практическим примером построения монолитного веб-приложения на базе шаблона [go-web-starter](https://github.com/webkimru/go-web-starter).

![ARVision — Архивное портфолио веб-разработки](static/i/arvision.png)

## Основные возможности

- **Лента портфолио по годам (`/`):** хронологический каталог проектов (2000–2017) с якорной навигацией (`#y2017` ... `#y2000`) и просмотром карточек в модальных окнах Fancybox.
- **Карточки проектов и короткие ссылки:**
    - Канонические ЧПУ-страницы `/portfolio/{year}/{slug}` с галереей скриншотов.
    - Короткие редирект-ссылки `/x/{xpath}` и редиректы по годам `/portfolio/{year}` → `/#y{year}` (HTTP `301`).
- **Информационные разделы и обратная связь:**
    - Страницы «Об авторе» (`/about`) и «Контакты» (`/contacts`), работающие как внутри модальных окон (`iframe`), так и при прямом открытии в браузере.
    - Форма «Задать вопрос» (`GET /order`, `POST /order`) с поддержкой обычных HTML-запросов и jQuery AJAX (`X-Requested-With: XMLHttpRequest`) и сохранением заявок в SQLite (`T_orders`).
- **SEO и микроразметка:**
    - Уникальные `title`, `description`, `canonical`, OpenGraph и Schema.org JSON-LD (`WebSite`, `ProfilePage`).
- **Автономная база данных:** встроенный драйвер SQLite без CGO (`modernc.org/sqlite`) и автоматическое применение SQL-миграций при старте (`goose`).

## Стек технологий

- **Язык:** Go (1.27+)
- **Роутер и middleware:** `go-chi/chi/v5`
- **Шаблонизатор:** `CloudyKit/jet/v6`
- **База данных и миграции:** SQLite (`modernc.org/sqlite`) + `pressly/goose/v3`
- **Фронтенд:** оригинальная адаптивная вёрстка (HTML5, CSS3, jQuery, Fancybox v2)

## Структура проекта

```text
├── cmd/app/                     # Точка входа приложения
├── internal/
│   ├── app/
│   │   ├── config/              # Загрузка конфигурации из переменных окружения (.env)
│   │   ├── handlers/            # HTTP-хендлеры страниц, редиректов и формы (HTML + AJAX)
│   │   ├── middleware/          # Кастомные middleware (MethodOverride и др.)
│   │   ├── models/              # Модели данных портфолио, страниц и заявок
│   │   ├── repository/sqlite/   # Слой работы с SQLite
│   │   ├── app.go               # Инициализация зависимостей и HTTP-сервера
│   │   └── routes.go            # Конфигурация маршрутов и раздача статики
│   └── service/                 # Бизнес-логика и валидация
├── migrations/                  # SQL-миграции схемы БД и стартового каталога работ
├── pkg/logger/                  # Структурированное логирование (zap)
├── static/                      # Статические ресурсы (CSS, JS, библиотеки, изображения работ, архивные макеты /v/*)
└── views/                       # HTML-шаблоны Jet (layouts/base.jet, home.jet, work.jet и др.)
```

## Быстрый старт (локально)

1. Клонируйте репозиторий и создайте файл конфигурации `.env`:
   ```bash
   git clone https://github.com/webkimru/go-arvision
   cd go-arvision
   cp .env.example .env
   ```

2. Убедитесь, что в `.env` для локальной разработки включён режим `debug` (чтобы шаблоны Jet перечитывались без перезапуска сервера):
   ```env
   APP_LOG_LEVEL=debug
   APP_HTTP_PORT=8080
   APP_DB_PATH=./data.db
   APP_VIEWS_DIR=./views
   APP_STATIC_DIR=./static
   ```

3. Запустите приложение:
   ```bash
   go run ./cmd/app
   ```
   При первом запуске автоматически создастся файл `data.db` и применятся все миграции из папки `migrations/`. Сайт будет доступен по адресу `http://localhost:8080`.

## Проверки и сборка под Linux

Запуск линтера, тестов и сборка статического бинарника под Linux (`amd64`):

```bash
golangci-lint run ./...
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o arvision-linux-amd64 ./cmd/app
```

## Деплой в продакшен (systemd + Caddy)

1. Скопируйте на сервер бинарник `arvision`, директории `views/` и `static/`, а также создайте рабочую директорию `data/` для SQLite:
   ```bash
   mkdir -p /opt/apps/arvision/data
   ```

2. Создайте `/opt/apps/arvision/.env`:
   ```env
   APP_LOG_LEVEL=info
   APP_HTTP_PORT=8081
   APP_DB_PATH=/opt/apps/arvision/data/arvision.db
   APP_VIEWS_DIR=/opt/apps/arvision/views
   APP_STATIC_DIR=/opt/apps/arvision/static
   ```

3. Настройте юнит `/etc/systemd/system/arvision.service` от пользователя `www-data` и запустите сервис (`systemctl enable --now arvision`).

4. В `Caddyfile` настройте прямую раздачу статики и проксирование динамических маршрутов на Go-приложение:
   ```caddyfile
    www.arvision.ru {
        redir https://arvision.ru{uri} permanent
    }

    arvision.ru {
        encode zstd gzip

        # Legacy SEO 301 redirects
        redir /ob-avtore /about permanent
        redir /ob-avtore/ /about permanent
        redir /portfolio / permanent
        redir /portfolio/ / permanent

        # Remove trailing slash (except root / and static HTML demos under /v/*)
        @trailingSlash {
            path_regexp slash ^/(.+)/$
            not path /v/*
        }
        redir @trailingSlash /{re.slash.1} permanent

        # Serve static files directly from disk
        @static path /i/* /libs/* /js/* /v/* /_fonts.css /_header.css /_main.css /_media.css /compiled.min.css /compiled.min.ie.css
        handle @static {
            root * /opt/apps/arvision/static
            file_server
        }

        # Proxy dynamic routes to Go app
        handle {
            reverse_proxy 127.0.0.1:8081
        }
    }
   ```

## Лицензия

Код приложения распространяется под лицензией MIT. Контент, дизайн и материалы портфолио принадлежат Алексею Якимчуку.
