# Этап 1: Сборка
FROM golang:1.25-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной исходный код
COPY . .

# Обновляем go.mod, чтобы включить локальные пакеты
#RUN go mod tidy

# Собираем приложение. Флаги -ldflags="-w -s" убирают отладочную информацию, уменьшая размер.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /api-gateway

# Этап 2: Запуск
FROM alpine:latest

# Копируем собранный бинарник из этапа сборки
COPY --from=builder /api-gateway /api-gateway

# Копируем файл конфигурации
COPY --from=builder /app/config/local.yml /app/config/local.yml

# Указываем, что контейнер будет слушать порт 8080
EXPOSE 8080

# Команда для запуска приложения
CMD ["/api-gateway"]
