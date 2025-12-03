# Notification Service

The Notification Service is a microservice responsible for sending various types of notifications (primarily emails) to users based on events received from Apache Kafka.

## Features

*   **Kafka Consumer:** Listens to a Kafka topic for notification events.
*   **Email Sending:** Utilizes SMTP to send confirmation emails, password reset links, password change notifications, and email update confirmations.
*   **Dead-Letter Queue (DLQ) Handling:** Messages that cannot be processed (e.g., malformed, persistent errors) are sent to a DLQ topic for later inspection and reprocessing.
*   **Graceful Shutdown:** Handles system signals for a clean shutdown of Kafka consumers and producers.

## Architecture

The Notification Service is built with Go. Its main components include:

*   **Kafka Consumer:** Reads messages from the `notifications` Kafka topic.
*   **Email Sender:** Composes and sends emails using configured SMTP settings.
*   **Kafka Producers:** Sends messages to DLQ (`notifications_dlq`) and a `processed` topic (`notifications_dlq_processed`) for auditing and management.

## Kafka Interaction

The service consumes messages from the `notifications` topic. Each message is expected to be a JSON object conforming to the `NotificationMessage` structure.

### `NotificationMessage` Structure

```json
{
  "user_id": "string",
  "email": "string",
  "type": "string", // e.g., "registration_confirmation", "password_reset", "email_update_confirmation", "password_changed"
  "token": "string" // Optional, for tokens like confirmation or reset
}
```

### Supported Notification Types

1.  **`registration_confirmation`**: Sends an email with a link to confirm user registration.
2.  **`password_reset`**: Sends an email with a link to reset the user's password.
3.  **`email_update_confirmation`**: Sends an email with a link to confirm a new email address.
4.  **`password_changed`**: Sends an email notifying the user that their password has been changed.

## Dead-Letter Queue (DLQ)

Messages that fail processing are sent to the `notifications_dlq` topic. A separate CLI utility, `dlq-handler`, is provided to inspect, fix, and reprocess these messages.

## Configuration

The Notification Service is configured via `config/local.yml` and environment variables. Key configuration parameters include:

*   **`FrontendURL`**: Base URL of the frontend application, used for constructing email links.
*   **Kafka Settings (`kafka` section):**
    *   `Brokers`: List of Kafka broker addresses (e.g., `kafka:29092`).
    *   `NotificationsTopic`: Main topic for incoming notification events (default: `notifications`).
    *   `NotificationsDLQTopic`: Topic for dead-letter messages (default: `notifications_dlq`).
    *   `NotificationsProcessedTopic`: Topic for recording processed message offsets (default: `notifications_dlq_processed`).
    *   `Consumer`:
        *   `MinBytes`, `MaxBytes`: Min/Max batch size for fetching messages.
        *   `MaxWait`: Max duration to wait for a batch.
        *   `CommitInterval`: Interval for committing offsets.
*   **SMTP Settings (`smtp` section):**
    *   `Host`, `Port`: SMTP server address and port.
    *   `Username`, `Password`: Credentials for SMTP authentication.
    *   `From`: Email address to use as the sender.

## Building and Running

### Prerequisites

*   Go (version 1.25.3 or later)
*   Apache Kafka
*   SMTP Server access
*   Docker and Docker Compose (for running the entire project)

### Build

To build the Notification Service, navigate to the `notification-service` directory and run the Go build command:

```bash
cd notification-service
go build -o notification-service ./cmd/server
```

This will create an executable named `notification-service`.

### Run (Development)

The Notification Service can be run directly:

```bash
cd notification-service
./notification-service
```

Or as part of the Docker Compose setup for the entire project.

### Run (Docker Compose)

The Notification Service is part of the `docker-compose.yml` setup. Ensure your `.env` file is configured correctly, then run:

```bash
docker-compose up --build notification-service
```

---