# Микросервис Аутентификации и Пользователей (user-service)

## 1. Обзор

`user-service` — это gRPC-сервис, написанный на Go, который является частью микросервисной системы. Он отвечает за все операции, связанные с пользователями: регистрацию, аутентификацию, управление профилем и восстановление доступа.

**Основные технологии:**
- **Язык:** Go
- **API:** gRPC
- **База данных:** PostgreSQL
- **Брокер сообщений:** Apache Kafka (для взаимодействия с другими сервисами)
- **ORM:** GORM
- **Конфигурация:** `cleanenv`
- **Логирование:** `slog` (стандартная библиотека Go)
- **Валидация:** `protoc-gen-validate`

---

## 2. Архитектура

Проект имеет структуру, близкую к "Чистой Архитектуре" (Clean Architecture), что обеспечивает слабую связность и хорошую тестируемость компонентов.

- `/cmd/server/main.go`: Точка входа в приложение. Инициализирует все компоненты (конфигурацию, логгер, БД, репозитории, сервисы, хендлеры) и запускает gRPC-сервер.
- `/internal`: Внутренняя логика сервиса, не предназначенная для импорта другими проектами.
  - `/auth`: Логика генерации и управления токенами (JWT).
  - `/config`: Логика загрузки и парсинга конфигурации.
  - `/db`: Инициализация подключения к PostgreSQL и автомиграция схемы.
  - `/domain`: Описание основных бизнес-сущностей (например, `User`).
  - `/handler`: gRPC-хендлеры, которые принимают запросы, вызывают бизнес-логику и возвращают ответы.
    - `/middleware`: gRPC-перехватчики (interceptors) для логирования, аутентификации и ограничения частоты запросов.
  - `/repository`: Слой для взаимодействия с базой данных (CRUD-операции).
  - `/service`: Слой бизнес-логики. Здесь инкапсулированы основные сценарии использования (регистрация, логин и т.д.).
  - `/transport/kafka`: Компоненты для взаимодействия с Kafka (например, `KafkaProducer`).
- `/pkg/user_service`: Go-код, автоматически сгенерированный из `.proto` файлов.

---

## 3. API (gRPC)

Контракт сервиса определен в файле `proto-definitions/user_service/user_service.proto`.

### Публичные методы (не требуют аутентификации)

- `Register(RegisterRequest) returns (RegisterResponse)`
  - Регистрирует нового пользователя. Требует `username`, `email`, `password`.
- `Login(LoginRequest) returns (LoginResponse)`
  - Аутентифицирует пользователя по `email` и `password`. Возвращает `access_token` и `refresh_token`.
- `RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse)`
  - Обновляет пару токенов. Принимает `refresh_token`, возвращает новую пару `access_token` и `refresh_token`.
- `ConfirmRegistration(ConfirmRegistrationRequest) returns (ConfirmRegistrationResponse)`
  - Подтверждает email пользователя по токену из письма.
- `RequestPasswordReset(RequestPasswordResetRequest) returns (RequestPasswordResetResponse)`
  - Инициирует процедуру сброса пароля.
- `ConfirmPasswordReset(ConfirmPasswordResetRequest) returns (ConfirmPasswordResetResponse)`
  - Устанавливает новый пароль, используя токен сброса.

### Защищенные методы (требуют JWT аутентификации)

- `UpdateEmail(UpdateEmailRequest) returns (UpdateEmailResponse)`
  - Обновляет email текущего пользователя.
- `UpdateUsername(UpdateUsernameRequest) returns (UpdateUsernameResponse)`
  - Обновляет `username` текущего пользователя.
- `GetUser(GetUserRequest) returns (GetUserResponse)`
  - Получает информацию о пользователе по его ID.
- `ChangePassword(ChangePasswordRequest) returns (ChangePasswordResponse)`
  - Позволяет авторизованному пользователю сменить свой пароль.

---

## 4. Конфигурация

Конфигурация загружается из файла и может быть переопределена переменными окружения.

- **Путь к файлу по умолчанию:** `config/local.yml`
- **Переопределение пути:** `export CONFIG_PATH=config/prod.yml`

**Параметры конфигурации:**

| Параметр           | YAML-ключ              | Переменная окружения     | Описание                                          |
| :----------------- | :--------------------- | :----------------------- | :------------------------------------------------ |
| Среда              | `env`                  | `ENV`                    | Название среды (`local`, `prod`). Влияет на формат логов. |
| gRPC Порт          | `grpc.port`            | `GRPC_PORT`              | Порт, на котором запускается gRPC-сервер.           |
| DSN PostgreSQL     | `database.dsn`         | `DATABASE_URL`           | Строка подключения к базе данных.                   |
| Брокеры Kafka      | `kafka.brokers`        | `KAFKA_BROKERS`          | Список адресов брокеров Kafka (через запятую).       |
| Топик уведомлений  | `kafka.notifications_topic`| `KAFKA_NOTIFICATIONS_TOPIC`| Топик Kafka для уведомлений.                        |
| Секрет JWT         | `jwt.secret`           | `JWT_SECRET`             | Секретный ключ для подписи JWT-токенов.             |
| Access Token TTL   | `jwt.access_token_ttl` | `JWT_ACCESS_TOKEN_TTL`   | Срок жизни Access Token (по умолчанию: 15m).        |
| Refresh Token TTL  | `jwt.refresh_token_ttl`| `JWT_REFRESH_TOKEN_TTL`  | Срок жизни Refresh Token (по умолчанию: 720h).       |
| Длина токена подтверждения | `token.confirmation_length` | `TOKEN_CONFIRMATION_LENGTH` | Длина токена для подтверждения регистрации.       |
| Длина токена сброса | `token.reset_length`   | `TOKEN_RESET_LENGTH`     | Длина токена для сброса пароля.                     |
| Длина Refresh Token | `token.refresh_length` | `TOKEN_REFRESH_LENGTH`   | Длина случайного Refresh Token.                     |

---

## 5. Запуск и развертывание

### Предварительные требования

*   Go (версия 1.25.3 или новее)
*   `protoc` (компилятор Protocol Buffers)
*   `protoc-gen-go`, `protoc-gen-go-grpc` и `protoc-gen-validate` плагины
*   PostgreSQL
*   Apache Kafka
*   Docker и Docker Compose (для запуска всего проекта)

### Build

Для сборки User Service перейдите в директорию `user-service` и выполните скрипт `build.sh`:

```bash
cd user-service
./build.sh
```

Этот скрипт сгенерирует необходимый gRPC-код, код валидации и скомпилирует приложение.

### Run (Development)

User Service можно запустить напрямую:

```bash
cd user-service
go run cmd/server/main.go
```

Или как часть установки Docker Compose для всего проекта.

### Run (Docker Compose)

User Service является частью установки `docker-compose.yml`. Убедитесь, что ваш файл `.env` настроен корректно, затем выполните:

```bash
docker-compose up --build user-service
```

---

## 6. Аутентификация

Аутентификация основана на паре **Access Token** и **Refresh Token**.

-   **Access Token:** Короткоживущий JWT (срок жизни настраивается через `JWT_ACCESS_TOKEN_TTL`), используется для доступа к защищенным gRPC-методам.
-   **Refresh Token:** Долгоживущий токен (срок жизни настраивается через `JWT_REFRESH_TOKEN_TTL`), хранится в базе данных и используется только для получения новой пары токенов. При каждом использовании `RefreshToken` старый refresh-токен отзывается и выпускается новый (ротация токенов).

### Как использовать

1.  При вызове защищенных методов (`UpdateEmail`, `UpdateUsername`, `GetUser`, `ChangePassword`) необходимо передавать Access Token в метаданных gRPC-запроса:
    -   **Ключ:** `authorization`
    -   **Значение:** `Bearer <ваш_access_token>`
2.  Когда клиент получает ошибку `Unauthenticated`, это означает, что Access Token истек. В этом случае клиент должен вызвать метод `RefreshToken`, передав в нем свой Refresh Token, чтобы получить новую пару токенов.

---

## 7. Взаимодействие с Kafka

Сервис отправляет сообщения в Kafka для асинхронного взаимодействия с другими сервисами (например, с `notification-service`).

-   **Топик:** `notifications` (настраивается через `KAFKA_NOTIFICATIONS_TOPIC`)
-   **Формат сообщения:** JSON

**Типы сообщений:**

1.  **Подтверждение регистрации**
    -   `type`: `"registration_confirmation"`
    -   `payload`: `{ "user_id": "...", "email": "...", "token": "..." }`
2.  **Запрос на сброс пароля**
    -   `type`: `"password_reset"`
    -   `payload`: `{ "user_id": "...", "email": "...", "token": "..." }`
3.  **Подтверждение смены email**
    -   `type`: `"email_update_confirmation"`
    -   `payload`: `{ "user_id": "...", "email": "...", "token": "..." }`
4.  **Пароль изменен**
    -   `type`: `"password_changed"`
    -   `payload`: `{ "user_id": "...", "email": "..." }`

---

## 8. Логирование и Валидация

-   **Логирование:** Используется структурированный логгер `slog`. В `local` среде логи выводятся в текстовом формате, в `prod` — в JSON.
-   **Валидация:** Входящие gRPC-запросы автоматически валидируются на основе правил, определенных в `.proto` файле (например, формат email, минимальная длина пароля). При нарушении правил клиент получает ошибку `InvalidArgument`.

---