# Go + Keycloak DDD Demo

Demo-проект на Go, который показывает интеграцию с Keycloak (OIDC/JWT), хранение пользователя в PostgreSQL и DDD-структуру кода.

## Что внутри

- Go API с endpoint'ами:
  - `GET /health` (публичный)
  - `GET /api/v1/me` (требует Bearer token от Keycloak)
- Keycloak realm (`go-demo`) импортируется автоматически через `docker-compose`
- PostgreSQL для хранения локальной пользовательской модели
- DDD-слои:
  - `internal/domain` — сущности и контракты
  - `internal/application` — сценарий синхронизации identity
  - `internal/infrastructure` — HTTP, Keycloak verifier, PostgreSQL, config

## Быстрый старт

1. Поднять сервисы:

```bash
docker compose up --build
```

2. Получить access token у Keycloak:

```bash
TOKEN=$(curl -s -X POST "http://localhost:8081/realms/go-demo/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=password" \
  -d "client_id=go-demo-client" \
  -d "username=demo" \
  -d "password=demo123" | jq -r '.access_token')
```

3. Вызвать защищенный endpoint:

```bash
curl -s http://localhost:8080/api/v1/me -H "Authorization: Bearer $TOKEN" | jq
```

Ожидаемый результат: профиль пользователя будет провален через Keycloak claims и сохранен/обновлен в таблице `users`.

## Локальный запуск без Docker для приложения

1. Подними только инфраструктуру:

```bash
docker compose up postgres keycloak
```

2. Скопируй env:

```bash
cp .env.example .env
```

3. Запусти API:

```bash
export $(cat .env | xargs) && go run ./cmd/api
```

## Примечание по demo-безопасности

В демо для верификации токенов включена гибкая проверка audience (`SkipClientIDCheck`), чтобы упростить быстрый запуск с Keycloak access token. Для production рекомендуется строго валидировать `aud`.
