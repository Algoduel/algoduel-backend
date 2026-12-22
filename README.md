# Backend

Ответственный: Артём Штанько. Подключается в общий репозиторий `algoduel` как submodule `backend/`.

## Запуск

Нужны Go 1.25+ и Docker с Compose v2.

Всё вместе (бэкенд, PostgreSQL, Redis):

```bash
docker compose up --build
```

Бэкенд из исходников, в Docker только базы:

```bash
docker compose up -d --wait postgres redis
cp .env.example .env
set -a; . ./.env; set +a
go run ./cmd/backend
```

Порты 5432 и 6379 те же, что у `make up` в общем репозитории, поэтому одновременно их не поднять.

- <http://localhost:8080/docs> — документация API
- `GET /healthz` — процесс отвечает
- `GET /readyz` — PostgreSQL и Redis доступны

Настройки задаются переменными окружения, пример в `.env.example`. Обязательны `DATABASE_URL` и `REDIS_URL`.

## Тесты

```bash
go test ./...
```

Тесты с настоящими базами пропускаются, если не заданы адреса:

```bash
export TEST_DATABASE_URL='postgres://algoduel:algoduel@localhost:5432/algoduel?sslmode=disable'
export TEST_REDIS_URL='redis://localhost:6379/0'
go test -race ./...
```

## Структура

| Путь | Что внутри |
| --- | --- |
| `cmd/backend` | точка входа: запуск и остановка сервера |
| `cmd/openapi` | запись описания API в файл |
| `internal/config` | настройки из переменных окружения |
| `internal/httpapi` | маршруты, обработчики, логирование запросов |
| `internal/postgres`, `internal/redis` | подключение к базам |
| `internal/judgequeue` | отправка посылок в `judge:submissions` |
| `docs/openapi.yaml` | описание API, создаётся по коду |

После изменения маршрутов выполните `go generate ./...`, иначе тест не пройдёт.

## Первые задачи

- [x] HTTP-сервер и структура пакетов (точка входа: `cmd/backend`)
- [ ] WebSocket: комната на двоих, рассылка событий матча
- [ ] Заглушка judge: читает `judge:submissions`, через секунду пишет случайный `api.Result`
- [ ] Состояние матча: раунды, HP, таймер после первого полного решения
- [ ] PostgreSQL: пользователи, матчи, посылки (миграции)

## Дальше

- [ ] Матчмейкинг по рейтингу, дружеский матч по ссылке
- [ ] Рейтинг (Elo или Glicko)
- [ ] Античит: приём пачек лога, проверка «лог воспроизводится в итоговый код», повтор, жалобы

Контракт с judge: репозиторий `algoduel-api` (в общем репозитории папка `api/`). Инфраструктура: `make up` в корне `algoduel`.
