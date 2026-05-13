# Finance Tracker

Финансовый трекер на `Go + Gin + PostgreSQL` с JWT-аутентификацией, REST API, аналитикой, отчётами, OpenAPI-спецификацией и Docker-инфраструктурой.

## Что реализовано

- Регистрация и логин пользователей через JWT.
- CRUD для категорий доходов и расходов.
- CRUD для транзакций с привязкой к пользователю и категории.
- Аналитика по категориям и тренд по месяцам через `GET /analytics`.
- Месячный отчёт через `GET /reports/monthly`.
- OpenAPI-документация в [docs/openapi.yaml](docs/openapi.yaml).
- Встроенный одностраничный UI с регистрацией, входом и Finance Tracker в [docs/dashboard.html](docs/dashboard.html).
- SQL-миграции для PostgreSQL в [migrations](migrations).
- Docker, `docker-compose` и Kubernetes-манифесты для развёртывания.
- Интеграционный тест `httptest + sqlite`.

## Структура

```text
cmd/server            # точка входа
internal/config       # конфигурация
internal/database     # подключение к БД
internal/models       # GORM-модели
internal/repository   # слой доступа к данным
internal/service      # бизнес-логика
internal/handlers     # HTTP-обработчики
internal/middleware   # JWT middleware
migrations            # SQL миграции
docs                  # OpenAPI и demo dashboard
deploy/k8s            # Kubernetes манифесты
tests                 # интеграционные тесты
```

## Быстрый старт

1. Скопируйте `.env.example` в `.env` и при необходимости измените значения.
2. Запустите инфраструктуру:

```bash
docker compose up --build
```

3. Приложение будет доступно по адресу `http://localhost:8080`.
4. Проверка:

```bash
curl http://localhost:8080/health
```

## Основные эндпоинты

### Auth

- `POST /auth/register`
- `POST /auth/login`

### Categories

- `POST /categories`
- `GET /categories`
- `PUT /categories/:id`
- `DELETE /categories/:id`

### Transactions

- `POST /transactions`
- `GET /transactions`
- `PUT /transactions/:id`
- `DELETE /transactions/:id`

### Analytics and Reports

- `GET /analytics`
- `GET /reports/monthly`

## Пример сценария

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'

curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'
```

Полученный JWT нужно передавать в заголовке:

```bash
Authorization: Bearer <token>
```

## Swagger / OpenAPI

- Главная страница приложения: `GET /`
- Альтернативный путь к UI: `GET /dashboard`
- Спецификация: `GET /swagger/openapi.yaml`

Для полноценного Swagger UI можно открыть `docs/openapi.yaml` через любой совместимый viewer или подключить Swagger UI/Nginx отдельным сервисом.

## Тесты

```bash
go test ./...
```

## Дальше можно улучшить

- Добавить refresh token flow.
- Вынести миграции в отдельный job или `golang-migrate`.
- Добавить пагинацию, сортировку и richer analytics.
- Подключить frontend на React/Vue поверх текущего API.
