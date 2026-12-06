# Service Mesh Test Stand

Two minimal Go microservices used as a test stand for an infra tool. No
databases, no auth, no external dependencies — everything is in-memory and
communication is plain HTTP.

| Service         | Default port | Purpose                                             |
| --------------- | ------------ | --------------------------------------------------- |
| `notes-service` | 8080         | CRUD for user notes (in-memory repository)          |
| `email-service` | 8081         | Simulated email delivery (logs instead of sending)  |

OpenAPI contracts live in [`api/`](api/).

## Run with docker compose

```sh
docker compose up --build
```

## Run locally

```sh
cd notes-service && go run . &
cd email-service && go run . &
```

## Configuration

Each service reads settings from defaults, an optional JSON config file
(`-config path/to/config.json`) and environment variables, which take
precedence:

```sh
# notes-service
NOTES_PORT=8080
EMAIL_SERVICE_URL=http://localhost:8081

# email-service
EMAIL_PORT=8081
```

## API overview

### notes-service

| Method | Path                | Description                                    |
| ------ | ------------------- | ---------------------------------------------- |
| GET    | `/notes`            | List all notes                                 |
| POST   | `/notes`            | Create a note (notifies email-service)         |
| GET    | `/notes/{id}`       | Find a note by id                              |
| PUT    | `/notes/{id}`       | Update a note (notifies email-service)         |
| DELETE | `/notes/{id}`       | Delete a note                                  |
| POST   | `/notes/{id}/send`  | Ask email-service to deliver this note         |
| GET    | `/healthz`          | Health check                                   |

### email-service

| Method | Path       | Description                                   |
| ------ | ---------- | --------------------------------------------- |
| POST   | `/emails`  | Simulate delivery: logs `Delivering <note_details> to <to>` |
| GET    | `/healthz` | Health check                                  |

## Tests

```sh
cd notes-service && go test ./...
cd email-service && go test ./...
```
