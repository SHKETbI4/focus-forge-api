# FocusForge API

FocusForge API is an educational REST-style API built with Go for managing focus sessions, tracking distractions, and collecting basic productivity statistics.

The project uses only the Go standard library and stores data in memory. It was built to practice HTTP handlers, JSON request/response handling, route parsing, validation, error handling, and concurrency-safe in-memory storage.

## Features

- Create, list, get, and delete focus sessions
- Filter sessions by status
- Manage session lifecycle:
  - `planned -> active`
  - `active -> completed`
  - `active -> failed`
- Track distractions for each focus session
- List and delete distractions
- Get aggregated productivity statistics
- Unified JSON error responses
- In-memory storage protected with `sync.RWMutex`

## Tech Stack

- Go
- `net/http`
- `encoding/json`
- `sync.RWMutex`
- In-memory storage
- REST-style API design

## Practiced Concepts

- HTTP server setup with Go standard library
- HTTP handlers and route registration
- Manual path parsing
- JSON request decoding
- JSON response encoding
- HTTP status codes
- Query parameters
- Domain models
- Validation
- Error handling
- Separation of concerns between models, storage, handlers, and errors
- Concurrent-safe access to shared in-memory data

## Project Structure

```text
cmd/api/main.go            Application entry point, route registration, server startup
internal/focus/model.go    Domain models and status parsing
internal/focus/storage.go  In-memory storage and business operations
internal/focus/handler.go  HTTP handlers, routing logic, JSON helpers
internal/focus/errors.go   Domain and API errors
```

## How to Run

```bash
go run ./cmd/api
```

The server starts on:

```text
http://localhost:8080
```

## API Endpoints

### Health

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |

### Sessions

| Method | Endpoint | Description |
|---|---|---|
| GET | `/sessions` | List all sessions |
| GET | `/sessions?status=planned` | Filter sessions by status |
| POST | `/sessions` | Create a new focus session |
| GET | `/sessions/{id}` | Get a session by ID |
| DELETE | `/sessions/{id}` | Delete a session by ID |
| PATCH | `/sessions/{id}/start` | Start a planned session |
| PATCH | `/sessions/{id}/complete` | Complete an active session |
| PATCH | `/sessions/{id}/fail` | Mark an active session as failed |

### Distractions

| Method | Endpoint | Description |
|---|---|---|
| GET | `/sessions/{id}/distractions` | List distractions for a session |
| POST | `/sessions/{id}/distractions` | Add a distraction to a session |
| DELETE | `/sessions/{id}/distractions/{distraction_id}` | Delete a distraction from a session |

### Statistics

| Method | Endpoint | Description |
|---|---|---|
| GET | `/stats` | Get aggregated productivity statistics |

## Session Statuses

A focus session can have one of the following statuses:

```text
planned
active
completed
failed
```

Allowed status transitions:

```text
planned -> active
active  -> completed
active  -> failed
```

Invalid transitions return `409 Conflict`.

## Request Examples

### Create Session

```http
POST /sessions
Content-Type: application/json
```

```json
{
  "title": "Learn Go HTTP",
  "goal": "Understand handlers, JSON, and routing",
  "duration_minutes": 60
}
```

### Start Session

```http
PATCH /sessions/1/start
```

### Complete Session

```http
PATCH /sessions/1/complete
Content-Type: application/json
```

```json
{
  "result_note": "Finished HTTP handlers practice"
}
```

### Fail Session

```http
PATCH /sessions/1/fail
Content-Type: application/json
```

```json
{
  "result_note": "Got distracted and could not finish"
}
```

### Add Distraction

```http
POST /sessions/1/distractions
Content-Type: application/json
```

```json
{
  "reason": "Telegram",
  "minutes": 5
}
```

## Response Examples

### Created Session

```json
{
  "id": 1,
  "title": "Learn Go HTTP",
  "goal": "Understand handlers, JSON, and routing",
  "duration_minutes": 60,
  "status": "planned",
  "created_at": "2026-05-27T12:00:00+03:00",
  "started_at": null,
  "finished_at": null,
  "result_note": ""
}
```

### Created Distraction

```json
{
  "id": 1,
  "session_id": 1,
  "reason": "Telegram",
  "minutes": 5,
  "created_at": "2026-05-27T12:15:00+03:00"
}
```

### Statistics

```json
{
  "total_sessions": 2,
  "planned_sessions": 0,
  "active_sessions": 0,
  "completed_sessions": 1,
  "failed_sessions": 1,
  "total_focus_minutes": 90,
  "total_distraction_minutes": 15,
  "completion_rate": 50
}
```

## Error Format

All API errors are returned in the same JSON format:

```json
{
  "error": "session not found"
}
```

Common errors:

```text
invalid json body
empty title
empty goal
invalid duration
invalid id
invalid status
invalid status transition
session not found
empty reason
invalid minutes
distraction not found
method not allowed
```

## HTTP Status Codes

| Code | Meaning |
|---|---|
| 200 OK | Successful GET or PATCH request |
| 201 Created | Resource successfully created |
| 204 No Content | Resource successfully deleted |
| 400 Bad Request | Invalid request data, invalid ID, invalid JSON body |
| 404 Not Found | Session or distraction not found |
| 405 Method Not Allowed | Unsupported HTTP method |
| 409 Conflict | Invalid session status transition |
| 500 Internal Server Error | Unexpected server error |

## Example Testing Flow

A simple flow for testing the API with Postman:

```text
1. POST   /sessions
2. GET    /sessions
3. PATCH  /sessions/1/start
4. POST   /sessions/1/distractions
5. GET    /sessions/1/distractions
6. PATCH  /sessions/1/complete
7. GET    /sessions?status=completed
8. GET    /stats
9. DELETE /sessions/1/distractions/1
10. DELETE /sessions/1
```

## Current Limitations

- Data is stored only in memory and disappears after restarting the server
- No database persistence
- No authentication
- No automated tests yet
- No pagination
- Manual route parsing is used instead of a router library

## Future Improvements

- Add PostgreSQL persistence
- Add unit and integration tests
- Add Docker support
- Add middleware for logging and panic recovery
- Add pagination for sessions and distractions
- Add structured logging
- Add authentication
- Add request validation helpers

## Purpose of the Project

This project was created as a practical backend exercise for learning Go HTTP API development without external frameworks. The main goal was to understand how backend applications are structured internally: models, storage, handlers, routing, validation, errors, and JSON API responses.
