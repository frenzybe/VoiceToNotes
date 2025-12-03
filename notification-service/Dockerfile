# Используем официальный образ Go для сборки
FROM golang:1.25-alpine AS builder

# Устанавливаем зависимости для сборки (например, git, если нужны приватные репозитории)
RUN apk add --no-cache git

WORKDIR /app

# Копируем go.mod и go.sum для загрузки зависимостей
COPY go.mod .
COPY go.sum .

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
# CGO_ENABLED=0 для статической сборки без зависимостей от glibc
# -a для пересборки всех пакетов
# -installsuffix cgo_no_shared для избежания использования разделяемых библиотек
# -ldflags "-s -w" для уменьшения размера бинарника (удаление отладочной информации)
RUN go build -o /notification-service ./cmd/server

# Используем минимальный образ для запуска
FROM alpine:latest

# Устанавливаем ca-certificates для работы с HTTPS (если нужно)
RUN apk --no-cache add ca-certificates

WORKDIR /app/

# Копируем собранный бинарник из образа builder
COPY --from=builder /notification-service /app/notification-service

# Копируем файл конфигурации
COPY --from=builder /app/config/local.yml /app/config/local.yml

# Копируем шаблоны email
COPY --from=builder /app/internal/email/templates /app/internal/email/templates

# Запускаем приложение
ENTRYPOINT ["/app/notification-service"]
