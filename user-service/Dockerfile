# Этап 1: Сборка приложения
# Используем официальный образ Go для сборки
FROM golang:1.25-alpine AS builder

# Устанавливаем git, который может понадобиться для загрузки зависимостей
RUN apk add --no-cache git

WORKDIR /app

# Копируем файлы управления зависимостями
COPY go.mod ./
COPY go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем остальной исходный код
COPY . .

# Собираем приложение
# CGO_ENABLED=0 для статической сборки
# -ldflags "-s -w" для уменьшения размера бинарника
RUN go build -o /user-service ./cmd/server

# Этап 2: Создание минимального образа для запуска
# Используем минимальный образ Alpine
FROM alpine:latest

# Устанавливаем ca-certificates для HTTPS и TLS соединений
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Копируем собранный бинарник из образа builder
COPY --from=builder /user-service .

# Копируем файл конфигурации
COPY --from=builder /app/config/local.yml ./config/local.yml

# Открываем gRPC-порт (хотя он не будет опубликован наружу, это хорошая практика)
EXPOSE 50051

# Запускаем приложение
ENTRYPOINT ["/root/user-service"]
