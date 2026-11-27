# go-web-starter

Минималистичный стартовый шаблон веб-приложения на Go без Docker, заточенный под развертывание на VPS (Ubuntu + Caddy + systemd + SQLite).

## Стек

* **Роутер:** [go-chi/chi/v5](https://github.com)
* **Шаблонизатор:** [CloudyKit/jet/v6](https://github.com) (шаблоны загружаются с диска, в режиме `debug` обновляются без перезапуска)
* **База данных:** SQLite без CGO ([modernc.org/sqlite](https://go.dev)) в режиме `WAL`
* **Конфигурация:** [ilyakaznacheev/cleanenv](https://github.com) (`.env` локально, переменные окружения в продакшене)
* **Логирование:** [go.uber.org/zap](https://uber.org)

---

## Структура проекта

```text
├── cmd/
│   └── app/
│       └── main.go              # Точка входа и инъекция метаданных сборки (-ldflags)
├── internal/
│   ├── app/
│   │   ├── app.go               # Инициализация зависимостей и graceful shutdown
│   │   ├── routes.go            # Настройка роутера и middleware
│   │   ├── config/              # Загрузка и валидация конфигурации
│   │   ├── handlers/            # HTTP-обработчики и рендеринг шаблонов
│   │   ├── middleware/          # Кастомные middleware (MethodOverride и др.)
│   │   ├── models/              # Модели данных и HTMLTemplateData
│   │   └── repository/          # Слой работы с данными (inmemory, sqlite)
│   └── service/                 # Бизнес-логика приложения
├── migrations/                  # SQL-миграции
├── pkg/
│   ├── httpserver/              # Обертка над net/http.Server с таймаутами
│   ├── logger/                  # Абстракция над uber-go/zap
│   └── sqlite/                  # Подключение к SQLite (WAL, busy_timeout, foreign_keys)
├── static/                      # CSS, JS, изображения (в продакшене отдает Caddy)
├── views/                       # HTML-шаблоны Jet
└── .env.example                 # Пример конфигурации окружения
```

---

## Быстрый старт (локальная разработка)

1. Создайте новый проект из шаблона и поменяйте имя модуля в `go.mod` и импортах:
   ```bash
   go mod edit -module my-project
   ```

2. Скопируйте файл окружения и запустите сервер:
   ```bash
   cp .env.example .env
   go run ./cmd/app
   ```

3. Откройте в браузере `http://localhost:8080`.

---

## Переменные окружения

| Переменная | По умолчанию | Описание |
| :--- | :--- | :--- |
| `APP_LOG_LEVEL` | `info` | Уровень логирования (`debug`, `info`, `warn`, `error`). При `debug` шаблоны перечитываются с диска на каждый запрос. |
| `APP_HTTP_PORT` | `8080` | Локальный порт HTTP-сервера (за прокси Caddy). |
| `APP_DB_PATH` | `./data.db` | Путь к файлу базы данных SQLite. |
| `APP_VIEWS_DIR` | `./views` | Путь к директории с шаблонами `.jet`. |
| `APP_STATIC_DIR` | `./static` | Путь к директории со статическими файлами. |

---

## Шпаргалка по разработке

* **Получение реального IP клиента в обработчиках** (за прокси Caddy):
  ```go
  ip := chimw.GetClientIP(r.Context())
  ```
* **Эмуляция `PUT`, `PATCH`, `DELETE` в HTML-формах:**
  Добавьте внутрь `<form method="POST">` скрытое поле:
  ```html
  <input type="hidden" name="_method" value="PUT">
  ```
* **Проверка линтером и запуск тестов:**
  ```bash
  golangci-lint run ./... && go test ./...
  ```

---

## Сборка и деплой на Linux (Ubuntu x86_64)

### 1. Сборка бинарника на macOS под Linux
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags="-s -w -X 'main.buildVersion=$(git describe --tags --always)' -X 'main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)' -X 'main.buildCommit=$(git rev-parse --short HEAD)'" \
  -o bin/app ./cmd/app
```

### 2. Структура на сервере (`/opt/apps/<site>`)
```text
/opt/apps/<site>/
├── app          # Скомпилированный бинарник
├── .env         # Переменные окружения продакшена (APP_LOG_LEVEL=info, APP_HTTP_PORT=8083)
├── data.db      # База данных SQLite
├── views/       # HTML-шаблоны
└── static/      # Статические файлы (отдаются напрямую через Caddy)
```

### 3. Юнит-файл `systemd` (`/etc/systemd/system/<site>.service`)
```ini
[Unit]
Description=<Site Name> Web Application
After=network.target

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/opt/apps/<site>
EnvironmentFile=/opt/apps/<site>/.env
ExecStart=/opt/apps/<site>/app
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

### 4. Конфигурация `Caddyfile`
```caddyfile
example.com, www.example.com {
    handle /static/* {
        root * /opt/apps/<site>
        file_server
    }

    handle {
        reverse_proxy localhost:8083
    }
}
```
