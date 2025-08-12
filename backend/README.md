# InstaCric Backend

A real-time cricket data backend service built with Go, featuring WebSocket connections and Google Cloud Storage integration.

## Architecture

- **WebSocket-only communication** - No REST APIs, real-time data streaming
- **Google Cloud Storage** - Static data management for players, teams, tournaments
- **In-memory data store** - Fast access with 20-hour flush cycles to GCS
- **Graceful shutdown** - Proper resource cleanup and data persistence

## Features

- Real-time cricket match data streaming
- Player statistics and profiles
- Team information and rankings
- Tournament schedules and results
- Automatic data synchronization with GCS
- Health monitoring endpoints

## Project Structure

```
backend/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── cache/                  # In-memory caching layer
│   ├── external/               # External API clients
│   ├── handlers/               # WebSocket handlers
│   ├── models/                 # Data models
│   ├── services/               # Business logic
│   ├── storage/                # GCS integration
│   └── websocket/              # WebSocket management
└── test/                       # Testing utilities
```

## Running the Application

### Prerequisites
- Go 1.21+
- Google Cloud Storage credentials
- Environment variables configured

### Local Development
```bash
go run cmd/main.go
```

### Docker
```bash
docker build -t instacric-backend .
docker run -p 8080:8080 instacric-backend
```

## Configuration

Set up the following environment variables:
- `GOOGLE_APPLICATION_CREDENTIALS` - Path to GCS service account JSON
- `GCS_BUCKET_NAME` - Google Cloud Storage bucket name
- `PORT` - Server port (default: 8080)

## WebSocket Endpoints

- `ws://localhost:8080/ws` - Main WebSocket connection for real-time data

## Health Check

- `GET /health` - Application health status

## Dependencies

Dependencies are managed outside this folder using Go modules. Run `go mod tidy` to install required packages.
