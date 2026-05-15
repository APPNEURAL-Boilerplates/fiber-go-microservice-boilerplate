# Fiber Go Microservice Boilerplate

Production-ready Go microservice boilerplate using Fiber.

## Features

- Fiber v2 with structured routing
- In-memory CRUD example (items)
- Graceful shutdown
- Health & readiness endpoints
- Go tests
- Docker & docker-compose

## Getting Started

```bash
make install
make dev
```

## Scripts

| Script | Description |
|--------|-------------|
| `make dev` | Run development server |
| `make build` | Build binary |
| `make test` | Run tests |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Service info |
| GET | `/api/v1/health` | Health check |
| GET | `/api/v1/ready` | Readiness check |
| GET | `/api/v1/items` | List items |
| POST | `/api/v1/items` | Create item |
| GET | `/api/v1/items/:id` | Get item |
