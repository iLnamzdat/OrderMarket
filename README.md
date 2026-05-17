# Order Market Service

Order Market Service — учебный backend-сервис для управления заказами.

Проект реализован на Go с использованием Gin, PostgreSQL, Docker Compose, Swagger и миграций базы данных.

---

## Содержание

- [Описание](#описание)
- [Функциональность](#функциональность)
- [Технологии](#технологии)
- [Структура проекта](#структура-проекта)
- [Быстрый запуск](#быстрый-запуск)
- [Настройка окружения](#настройка-окружения)
- [Запуск проекта](#запуск-проекта)
- [Миграции базы данных](#миграции-базы-данных)
- [Swagger-документация](#swagger-документация)
- [API Endpoints](#api-endpoints)
- [Примеры запросов](#примеры-запросов)
- [Команды Makefile](#команды-makefile)

---

## Описание

Order Market Service — это backend-приложение для работы с заказами.

Сервис позволяет:

- создавать заказы;
- получать информацию о заказе;
- оплачивать заказ;
- отменять заказ;
- проверять состояние приложения через healthcheck;
- просматривать API через Swagger UI.

Проект предназначен для демонстрации базовой серверной архитектуры на Go: транспортный слой, сервисный слой, слой работы с базой данных, миграции и контейнеризация.

---

## Функциональность

В проекте реализованы основные операции с заказами:

- создание нового заказа;
- получение заказа по идентификатору;
- перевод заказа в статус оплаты;
- отмена заказа;
- хранение заказов в PostgreSQL;
- автоматический запуск приложения и базы данных через Docker Compose;
- проверка готовности сервиса через `/health`;
- Swagger-документация API.

---

## Технологии

В проекте используются:

- Go;
- Gin;
- PostgreSQL 16;
- Docker;
- Docker Compose;
- Makefile;
- golang-migrate;
- Swagger / Swaggo.

---

## Структура проекта

```text
.
├── cmd/
│   └── main.go
├── deploy/
│   ├── .env.example
│   └── docker-compose.yml
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── db/
│   │   └── migrations/
│   ├── domain/
│   ├── repository/
│   ├── service/
│   └── transport/
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

### Кратко по основным директориям

| Путь | Назначение |
|---|---|
| `cmd/` | Точка входа в приложение |
| `deploy/` | Файлы для запуска через Docker Compose |
| `docs/` | Swagger-документация |
| `internal/db/migrations/` | SQL-миграции базы данных |
| `internal/domain/` | Доменные модели |
| `internal/repository/` | Работа с базой данных |
| `internal/service/` | Бизнес-логика |
| `internal/transport/` | HTTP-роуты и обработчики |
| `Dockerfile` | Инструкция сборки Docker-образа приложения |
| `Makefile` | Команды для запуска, миграций, сборки и тестов |

---

## Быстрый запуск

Самый короткий сценарий запуска проекта:

```bash
git clone https://github.com/USERNAME/GoCurs_OrderMarket.git
cd GoCurs_OrderMarket
cp deploy/.env.example deploy/.env
make up
make migrate-up
curl http://localhost:8080/health
```

После этого приложение будет доступно по адресу:

```text
http://localhost:8080
```

Swagger-документация будет доступна по адресу:

```text
http://localhost:8080/swagger/index.html
```

Если команда:

```bash
curl http://localhost:8080/health
```

возвращает успешный ответ, значит приложение запущено корректно.

---

## Настройка окружения

В проекте используется файл окружения:

```text
deploy/.env
```

Он не должен попадать в Git, потому что может содержать пароли и другие чувствительные данные.

Для запуска нужно создать `.env` на основе примера:

```bash
cp deploy/.env.example deploy/.env
```

Пример содержимого `deploy/.env.example`:

```env
# PostgreSQL
POSTGRES_DB=orders_db
POSTGRES_USER=order_user
POSTGRES_PASSWORD=order_password
POSTGRES_PORT=5432

# Приложение
APP_PORT=8080

# URL для приложения внутри Docker.
# Важно: host = postgres, потому что postgres — это имя сервиса в docker-compose.yml
DATABASE_URL=postgres://order_user:order_password@postgres:5432/orders_db?sslmode=disable

# URL для миграций с хоста.
# Важно: host = localhost, потому что make migrate-up запускается не внутри Docker
MIGRATIONS_DATABASE_URL=postgres://order_user:order_password@localhost:5432/orders_db?sslmode=disable
```

### Почему два разных URL для базы

В Docker Compose приложение и база данных находятся в одной внутренней Docker-сети.

Поэтому приложение обращается к базе так:

```text
postgres:5432
```

А команды миграций запускаются с компьютера пользователя, поэтому они обращаются к базе так:

```text
localhost:5432
```

Из-за этого используются две переменные:

| Переменная | Где используется | Host |
|---|---|---|
| `DATABASE_URL` | внутри контейнера приложения | `postgres` |
| `MIGRATIONS_DATABASE_URL` | на компьютере пользователя | `localhost` |

---

## Запуск проекта

### 1. Запустить контейнеры

```bash
make up
```

Команда:

- собирает Docker-образ приложения;
- запускает PostgreSQL;
- запускает backend-приложение;
- подключает приложение к базе данных.

### 2. Проверить состояние контейнеров

```bash
make ps
```

Ожидаемо должны быть контейнеры:

```text
orders_postgres
orders_app
```

Пример успешного состояния:

```text
orders_postgres   Up ... healthy
orders_app        Up ... healthy
```

Если у `orders_app` сначала отображается:

```text
health: starting
```

это нормально. Нужно подождать несколько секунд и снова выполнить:

```bash
make ps
```

### 3. Применить миграции

```bash
make migrate-up
```

Если вывод:

```text
no change
```

это нормально. Это значит, что миграции уже применены.

### 4. Проверить healthcheck

```bash
curl http://localhost:8080/health
```

Ожидаемый результат:

```json
{
  "status": "ok"
}
```

Фактический формат ответа зависит от реализации обработчика `/health`.

### 5. Открыть Swagger

В браузере открыть:

```text
http://localhost:8080/swagger/index.html
```

### 6. Посмотреть логи приложения

```bash
make logs
```

Чтобы выйти из просмотра логов:

```text
Ctrl + C
```

Если после этого появится:

```text
Error 130
```

это нормально. Это означает, что просмотр логов был остановлен вручную.

### 7. Остановить проект

```bash
make down
```

---

## Миграции базы данных

В проекте используется `golang-migrate`.

### Применить миграции

```bash
make migrate-up
```

### Откатить одну миграцию

```bash
make migrate-down
```

### Посмотреть текущую версию миграции

```bash
make migrate-version
```

### Создать новую миграцию

```bash
make migrate-create name=create_orders_table
```

После выполнения команды появятся два файла:

```text
internal/db/migrations/000001_create_orders_table.up.sql
internal/db/migrations/000001_create_orders_table.down.sql
```

В `.up.sql` описывается применение миграции.

В `.down.sql` описывается откат миграции.

Пример:

```sql
-- up.sql
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    amount NUMERIC NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

```sql
-- down.sql
DROP TABLE IF EXISTS orders;
```

---

## Swagger-документация

Swagger UI доступен после запуска приложения:

```text
http://localhost:8080/swagger/index.html
```

Swagger позволяет:

- посмотреть список эндпоинтов;
- посмотреть request/response-модели;
- отправлять тестовые запросы прямо из браузера;
- проверять коды ответов API.

Файлы Swagger-документации находятся в директории:

```text
docs/
```

Основные файлы:

```text
docs/docs.go
docs/swagger.json
docs/swagger.yaml
```

Если аннотации Swagger были изменены, документацию можно пересобрать командой:

```bash
swag init -g cmd/main.go
```

Если `swag` не установлен:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

После установки может потребоваться добавить Go bin в PATH:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

---

## API Endpoints

| Метод | URL | Описание |
|---|---|---|
| `GET` | `/health` | Проверка состояния сервиса |
| `POST` | `/orders/` | Создание заказа |
| `GET` | `/orders/{id}` | Получение заказа по ID |
| `POST` | `/orders/{id}/pay` | Оплата заказа |
| `POST` | `/orders/{id}/cancel` | Отмена заказа |
| `GET` | `/swagger/index.html` | Swagger UI |

---

## Примеры запросов

### Healthcheck

```bash
curl http://localhost:8080/health
```

### Создание заказа

```bash
curl -X POST http://localhost:8080/orders/ \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "amount": 1500
  }'
```

### Получение заказа по ID

```bash
curl http://localhost:8080/orders/1
```

### Оплата заказа

```bash
curl -X POST http://localhost:8080/orders/1/pay
```

### Отмена заказа

```bash
curl -X POST http://localhost:8080/orders/1/cancel
```

---

## Команды Makefile

| Команда | Описание |
|---|---|
| `make help` | Показать список доступных команд |
| `make up` | Собрать и запустить контейнеры |
| `make down` | Остановить контейнеры |
| `make restart` | Перезапустить контейнеры |
| `make rebuild` | Пересобрать контейнеры без кэша |
| `make logs` | Посмотреть логи контейнеров |
| `make ps` | Показать состояние контейнеров |
| `make postgres-shell` | Открыть psql внутри контейнера PostgreSQL |
| `make migrate-create name=...` | Создать новую миграцию |
| `make migrate-up` | Применить миграции |
| `make migrate-down` | Откатить одну миграцию |
| `make migrate-force version=...` | Принудительно выставить версию миграции |
| `make migrate-version` | Показать текущую версию миграции |
| `make build` | Собрать локальный бинарный файл |
| `make run` | Запустить приложение локально |
| `make test` | Запустить тесты |
| `make tidy` | Обновить зависимости Go |
| `make clean` | Удалить локальные build-файлы |

---
