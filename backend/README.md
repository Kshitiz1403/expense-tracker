# Expense Tracker Backend

AI-powered expense tracking system that processes SMS transactions via webhook and extracts transaction details using LLM.

## Features

- 📱 SMS webhook ingestion with duplicate detection
- 🤖 LLM-based transaction extraction (OpenAI, Anthropic, NVIDIA NIM)
- ⚡ PostgreSQL-backed job queue (River)
- 🐳 Docker & Docker Compose ready
- 🔄 Automatic retries and error handling
- 🎯 90% confidence threshold for auto-approval

## Quick Start

### Development (Local Go Server)

1. **Start Dependencies**
   ```bash
   ./scripts/dev-start.sh
   ```
   This starts PostgreSQL in Docker.

2. **Configure Environment**
   ```bash
   cp .env.example .env
   # Edit .env: add your API key and set DB_PASSWORD=expense_tracker_dev
   ```

3. **Run Backend**
   ```bash
   # Option 1: With hot reload (recommended for development)
   air

   # Option 2: Standard run
   go run cmd/api/main.go
   ```

### Production (Full Docker)

1. **Configure Environment**
   ```bash
   cp .env.example .env
   # Edit .env with production values
   ```

2. **Deploy**
   ```bash
   ./scripts/deploy.sh
   ```

This builds and starts all services: the API on port 3049, PostgreSQL (internal only) and the River UI on port 8080.

## Docker Compose Files

- **`docker-compose.yml`**: Full stack (backend + postgres + River UI) - for production
- **`docker-compose.dev.yml`**: Just PostgreSQL - for development

## API Endpoints

All `/api` routes except login and the webhooks need an `Authorization: Bearer <token>` header.

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/auth/login` | Get a JWT |
| POST | `/api/webhooks/sms` | Receive SMS from SMS Gateway for Android |
| POST | `/api/webhooks/sms/v2` | Receive SMS from the SMS Forwarder app |
| GET | `/api/ping` | API status |
| GET, POST | `/api/categories` | List or create categories |
| GET | `/api/categories/:id` | Get a category |
| GET, POST | `/api/transactions` | List or create transactions |
| GET | `/api/transactions/export` | Export as CSV |
| GET | `/api/transactions/review` | Review queue |
| GET, PUT, DELETE | `/api/transactions/:id` | Get, update or delete a transaction |
| PUT | `/api/transactions/:id/approve` | Approve a reviewed transaction |
| GET | `/api/transactions/:id/trips` | Trips containing a transaction |
| GET, POST | `/api/trips` | List or create trips |
| GET, PUT, DELETE | `/api/trips/:id` | Get, update or delete a trip |
| GET, POST | `/api/trips/:id/transactions` | List or add trip transactions |
| DELETE | `/api/trips/:id/transactions/:tx_id` | Remove a transaction from a trip |
| GET | `/api/trips/:id/summary` | Trip spending summary |
| GET | `/api/analytics/summary` | Analytics summary |
| GET, POST | `/api/datasources` | List or add data sources |
| GET | `/api/datasources/:id/sms-config` | Download SMS Forwarder config |
| GET | `/api/sms` | List received SMS |
| POST | `/api/sms/:id/extract` | Run AI extraction on an SMS |
| POST | `/api/sms/:id/convert` | Convert an SMS to a transaction |

`docs/openapi.yaml` documents the category, transaction and SMS webhook endpoints in detail.

## Environment Variables

See `.env.example` for all configuration options:

- **Database**: PostgreSQL connection
- **LLM**: Provider (openai/anthropic/nvidia), API key, model
- **SMS**: Webhook configuration. `SMS_GATEWAY_SECRET` is required and must match the signing key in the phone app; unsigned webhooks are rejected
- **Auth**: Admin username, bcrypt password hash, JWT secret and expiry
- **Frontend**: Allowed CORS origin

`API_BASE_URL` is also supported: the public URL of this API, written into generated phone configs (default `http://localhost:8080`).

## Architecture

```
SMS Gateway → Webhook → River Queue → Worker
                                        ↓
                            SMS Parser → AI Service
                                        ↓
                                 Transaction DB
```

## Development

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Build
go build -o server cmd/api/main.go

# Run with hot reload (using air)
air
```

## Deployment

### Manual Deploy
```bash
docker compose up -d --build
```

### Health Check
```bash
./scripts/health-check.sh
```

### View Logs
```bash
docker compose logs -f backend
```

### Stop Services
```bash
docker compose down
```

## Database Migrations

Migrations are automatically applied on startup via GORM AutoMigrate.

To enable UUID extension:
```sql
-- migrations/000_enable_uuid.sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

## Tech Stack

- **Language**: Go 1.25+
- **Web Framework**: Gin
- **Database**: PostgreSQL 16
- **ORM**: GORM
- **Job Queue**: River (runs on PostgreSQL)
- **AI**: langchaingo (OpenAI, Anthropic), NVIDIA NIM API
- **Containerization**: Docker, Docker Compose

## Project Structure

```
backend/
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/          # Configuration
│   ├── handlers/        # HTTP handlers
│   ├── models/          # Database models
│   ├── repository/      # Data access layer
│   ├── services/        # Business logic
│   └── workers/         # River workers
├── migrations/          # Database migrations
├── scripts/             # Deployment scripts
├── docker-compose.yml   # Full stack (production)
├── docker-compose.dev.yml # PostgreSQL only (dev)
└── Dockerfile          # Multi-stage Go build
```

## License

MIT
