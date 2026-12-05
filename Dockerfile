# Один Dockerfile для всех четырёх Go-программ.
# Какую программу собрать, задаёт аргумент SERVICE (см. docker-compose.yaml).

# ---------- Этап 1. Генерация кода из .proto ----------
# Внутри контейнера ставятся protoc и плагины, поэтому на компьютере их ставить не нужно.
FROM golang:1.25 AS proto
ENV GOTOOLCHAIN=auto
RUN apt-get update \
 && apt-get install -y --no-install-recommends protobuf-compiler libprotobuf-dev \
 && rm -rf /var/lib/apt/lists/*
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10 \
 && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1 \
 && go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.3 \
 && go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.27.3
WORKDIR /src
COPY api ./api
# Получаются: *.pb.go (сообщения), *_grpc.pb.go (gRPC), *.pb.gw.go (REST → gRPC)
# и api.swagger.json (описание API для Swagger UI).
RUN mkdir -p /out/internal/pb /out/internal/gateway \
 && protoc -I api -I /usr/include \
    --go_out=/out/internal/pb --go_opt=paths=source_relative \
    --go-grpc_out=/out/internal/pb --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=/out/internal/pb --grpc-gateway_opt=paths=source_relative \
    --openapiv2_out=/out/internal/gateway --openapiv2_opt=allow_merge=true,merge_file_name=api \
    user/v1/user.proto car/v1/car.proto lesson/v1/lesson.proto

# ---------- Этап 2. Сгенерированные файлы для выгрузки на компьютер ----------
# Команда docker build --target generated --output . . кладёт их в папку проекта.
FROM scratch AS generated
COPY --from=proto /out/ /

# ---------- Этап 3. Сборка программы ----------
FROM golang:1.25-alpine AS build
ENV GOTOOLCHAIN=auto CGO_ENABLED=0
WORKDIR /src
COPY . .
# Свежесгенерированный код заменяет тот, что лежит в папке проекта.
COPY --from=proto /out/ ./
# go mod tidy дописывает зависимости в go.mod и go.sum, если их там ещё нет.
RUN go mod tidy && go mod download
ARG SERVICE
RUN test -n "$SERVICE" && go build -o /out/app ./cmd/${SERVICE}

# ---------- Этап 4. Маленький образ для запуска ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
