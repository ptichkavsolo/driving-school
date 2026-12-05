# Короткие команды для macOS и Linux. На Windows make обычно нет:
# все эти команды есть в README и в docs/INSTRUCTION.md в обычном виде.

# Пакеты, по которым считается покрытие: весь наш код, кроме
# сгенерированного internal/pb и точек входа cmd.
COVERPKG = ./config/...,./internal/app/...,./internal/kafka/...,./internal/user/...,./internal/car/...,./internal/lesson/...,./internal/gateway/...

.PHONY: generate tidy build test cover cover-html up down reset logs

# Сгенерировать gRPC-код, REST-прокси и swagger.json из файлов в api/
generate:
	docker build --target generated --output . .

# Скачать зависимости и записать их в go.mod и go.sum
tidy:
	go mod tidy

# Проверить, что все программы собираются
build:
	go build ./...

# Запустить unit-тесты
test:
	go test ./...

# Запустить тесты и показать покрытие (последняя строка total)
cover:
	go test ./... "-coverpkg=$(COVERPKG)" "-coverprofile=coverage.out"
	go tool cover "-func=coverage.out"

# Отчёт о покрытии в виде страницы coverage.html
cover-html: cover
	go tool cover "-html=coverage.out" -o coverage.html

# Собрать и запустить все контейнеры
up:
	docker compose up --build

# Остановить контейнеры
down:
	docker compose down

# Остановить контейнеры и удалить данные базы (миграции выполнятся заново)
reset:
	docker compose down -v

# Смотреть логи Go-сервисов
logs:
	docker compose logs -f user-service car-service lesson-service api-gateway
