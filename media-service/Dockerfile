# Этап 1: Сборка
FROM golang:1.25-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /media-service ./cmd/server

# Этап 2: Запуск
FROM alpine:latest

WORKDIR /app

# Копируем собранный бинарник из этапа сборки
COPY --from=builder /media-service /app/media-service

# Копируем файл конфигурации
COPY --from=builder /app/config/local.yml /app/config/local.yml

# Запускаем приложение
ENTRYPOINT ["/app/media-service"]
