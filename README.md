# Автошкола: учёт практических занятий по вождению

Индивидуальный учебный проект на Go. Система хранит учеников, инструкторов, администраторов и автомобили, позволяет создавать практические занятия, записывать на них учеников, отменять их, отмечать проведёнными и смотреть расписание.

Подробная инструкция для запуска с нуля, сценарий демонстрации и загрузка на GitHub лежат в [docs/INSTRUCTION.md](docs/INSTRUCTION.md).

## Технологии

| Что | Зачем |
|---|---|
| Go 1.25 | Язык всех четырёх программ |
| gRPC и Protocol Buffers | Синхронные вызовы между сервисами |
| grpc-gateway | REST API поверх gRPC, генерируется из `.proto` |
| Swagger UI (OpenAPI 2.0) | Документация и проверка API в браузере |
| Apache Kafka 3.9 (KRaft) | Асинхронные события между сервисами |
| PostgreSQL 16 | Основная база данных |
| Redis 7 | Кэш расписания |
| Docker и Docker Compose | Запуск всех компонентов в контейнерах |
| testify, miniredis | Unit-тесты |

## Архитектура

```text
Браузер (Swagger UI)
        │  REST / HTTP, порт 8080
        ▼
   api-gateway ──gRPC──► user-service   :50051 ──► PostgreSQL, схема users
        │      ──gRPC──► car-service    :50052 ──► PostgreSQL, схема cars
        └────────gRPC──► lesson-service :50053 ──► PostgreSQL, схема lessons
                                │                 Redis (кэш расписания)
                                ├──gRPC──► user-service  (ученик и инструктор существуют?)
                                └──gRPC──► car-service   (автомобиль есть и доступен?)

Kafka:
   lesson-service ── LessonCreated, LessonCancelled ──► car-service
   car-service    ── CarUnavailable ──────────────────► lesson-service
```

Снаружи доступен только REST API у api-gateway. Внутри сервисы общаются по gRPC, когда ответ нужен сразу, и через Kafka, когда ответ не нужен.

## Микросервисы

| Сервис | Что делает | Данные |
|---|---|---|
| api-gateway | Принимает HTTP-запросы с JSON, передаёт их сервисам по gRPC, отдаёт Swagger UI | нет |
| user-service | Создание, список, просмотр, изменение и удаление пользователей. Пароль хранится как хеш bcrypt | `users.users` |
| car-service | Добавление, список, изменение, удаление автомобилей, смена статуса, проверка доступности. При переходе в `unavailable` отправляет `CarUnavailable` | `cars.cars` |
| lesson-service | Создание занятий с проверками, запись ученика, отмена, смена статуса, расписание с кэшем в Redis. Отправляет `LessonCreated` и `LessonCancelled`, обрабатывает `CarUnavailable` | `lessons.lessons` |

### Проверки при создании занятия

1. Время окончания позже времени начала.
2. Инструктор существует и имеет роль `instructor` (gRPC-вызов `GetUser` в user-service).
3. Ученик, если указан, существует и имеет роль `student` (тот же вызов).
4. Автомобиль существует и имеет статус `available` (gRPC-вызов `CheckCarAvailability` в car-service).
5. У инструктора нет другого запланированного занятия в это время.
6. У автомобиля нет другого запланированного занятия в это время.

### События Kafka

| Событие | Топик | Отправляет | Получает | Что делает получатель |
|---|---|---|---|---|
| LessonCreated | `lesson.created` | lesson-service | car-service | Пишет в лог, что автомобиль занят на занятии |
| LessonCancelled | `lesson.cancelled` | lesson-service | car-service | Пишет в лог, что бронь автомобиля снята |
| CarUnavailable | `car.unavailable` | car-service | lesson-service | Отменяет будущие запланированные занятия с этим автомобилем с причиной «автомобиль недоступен» |

### Кэш Redis

`GET /api/v1/schedule/{user_id}` сначала ищет ключ `schedule:user:{id}` в Redis. Если ключ есть, ответ берётся из кэша (`fromCache: true`). Если нет, данные читаются из PostgreSQL и сохраняются в Redis на 10 минут. При создании, записи, отмене и смене статуса занятия кэш ученика и инструктора удаляется.

## Структура проекта

```text
api/                   protobuf-контракты (user, car, lesson) и google/api для REST-адресов
cmd/                   точки входа: api-gateway, user-service, car-service, lesson-service
config/                чтение переменных окружения
internal/app/          подключение к PostgreSQL и Redis, запуск gRPC-сервера
internal/events/       описание событий Kafka и названия топиков
internal/kafka/        отправка и чтение сообщений Kafka
internal/user/         user-service: handler.go, service.go, storage.go и тесты
internal/car/          car-service: то же и events.go (приём событий занятий)
internal/lesson/       lesson-service: то же и cache.go (Redis), clients.go (gRPC-клиенты)
internal/gateway/      REST-прокси и Swagger UI
internal/pb/           сгенерированный код (появляется после генерации, руками не правится)
migrations/            SQL: схемы и таблицы
Dockerfile             сборка всех Go-программ и генерация кода
docker-compose.yaml    запуск всех контейнеров
Makefile               короткие команды для macOS и Linux
```

## Запуск

Нужны Go 1.25 или новее и Docker Desktop. Команды выполняются в папке проекта.

```bash
docker build --target generated --output . .
```

Генерирует gRPC-код в `internal/pb` и файл `internal/gateway/api.swagger.json`. Нужна только после изменения `.proto` и при первом запуске.

```bash
go mod tidy
```

Скачивает зависимости и записывает их в `go.mod` и `go.sum`.

```bash
docker compose up --build
```

Собирает и запускает все семь контейнеров: api-gateway, user-service, car-service, lesson-service, postgres, redis, kafka. Первый запуск занимает несколько минут.

Остановка: `Ctrl+C`, затем `docker compose down`. Удалить данные базы и выполнить миграции заново: `docker compose down -v`.

## Swagger

После запуска: http://localhost:8080/docs/index.html

Описание API в формате JSON: http://localhost:8080/swagger.json

## Тесты

```bash
go test ./...
```

Покрытие по нашему коду (без сгенерированного `internal/pb` и точек входа `cmd`):

```bash
go test ./... "-coverpkg=./config/...,./internal/app/...,./internal/kafka/...,./internal/user/...,./internal/car/...,./internal/lesson/...,./internal/gateway/..." "-coverprofile=coverage.out"
```

```bash
go tool cover "-func=coverage.out"
```

Последняя строка `total:` показывает общий процент. Отчёт в браузере:

```bash
go tool cover "-html=coverage.out" -o coverage.html
```

Кавычки в командах нужны для PowerShell, в macOS и Linux они тоже работают.

### Покрытие

Результат последнего запуска: **____ %** (впишите число из строки `total:` после запуска команды выше).

## Stepik

Курс на Stepik проходится отдельно. Если преподаватель попросит подтверждение, приложите сертификат или скриншот страницы с пройденным курсом.
