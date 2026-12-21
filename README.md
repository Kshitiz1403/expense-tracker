# Expense Tracker

A self-hosted expense tracker that turns bank and UPI SMS alerts into categorised transactions. An Android phone forwards incoming SMS to the backend, which filters out OTPs and promotions, uses an LLM to extract the details, and queues anything it is unsure about for review.

Built for a single user, with Indian bank messages (₹ / INR / Rs.) in mind.

## Features

- **Automatic capture**: transactions are created from forwarded SMS, with duplicate deliveries ignored
- **AI extraction**: amount, type, merchant, category and description, using OpenAI, Anthropic or NVIDIA NIM
- **Review queue**: extractions below 90% confidence wait for your approval
- **SMS browser**: see every received message and convert missed ones by hand
- **Transactions**: add, edit, annotate, filter, search and export to CSV
- **Trips**: group transactions and see a per-trip spending summary
- **Analytics**: monthly income and expense, category breakdown, top merchants and savings rate
- **Installable PWA**: responsive, with dark mode

## How it works

```
Android phone ──SMS──▶ Webhook ──▶ PostgreSQL ──▶ River job queue
                                                       │
                                                       ▼
Next.js app ◀── REST API ◀── Transaction ◀── LLM ◀── OTP / promo filter
                                  │
                                  └─ confidence < 90% ──▶ Review queue
```

## Repository layout

| Path | Contents |
|------|----------|
| [`backend/`](backend/README.md) | Go API and background worker (Gin, GORM, River, PostgreSQL) |
| [`frontend/`](frontend/README.md) | Next.js 15 web app (React 19, TypeScript, Tailwind CSS, Recharts) |
| [`sms-gateway/server/`](sms-gateway/server/README.md) | Bundled copy of the third-party SMS Gateway for Android server; optional |

## Getting started

You need Go 1.25+, Node.js 20+, Docker with Compose, and an API key for a supported LLM provider. Without a key the app still runs, but SMS are not converted automatically.

### 1. Backend

```bash
cd backend
cp .env.example .env
./scripts/dev-start.sh     # starts PostgreSQL in Docker
go run ./cmd/api           # http://localhost:8080
```

Before running the API, edit `.env`:

- `DB_PASSWORD`: `expense_tracker_dev`, to match the development database
- `LLM_PROVIDER`, `LLM_API_KEY`, `LLM_MODEL`: your LLM provider
- `ADMIN_USERNAME`, `ADMIN_PASSWORD`: your login; the password is a bcrypt hash, in single quotes
- `JWT_SECRET`: a long random string

`.env.example` includes the commands for generating the hash and secret.

### 2. Frontend

In a second terminal, from the repository root:

```bash
cd frontend
npm install
npm run dev -- -p 3001     # http://localhost:3001
```

Port 3001 matches the backend's default `FRONTEND_URL`, which controls CORS. Set `NEXT_PUBLIC_API_URL` in `frontend/.env.local` if the API is not at `http://localhost:8080`.

### 3. Connect your phone

1. Set `API_BASE_URL` in `backend/.env` to a URL your phone can reach, then restart the API.
2. In the app, open **Data Sources**, add your device and download its config file.
3. Install [SMS Forwarder](https://github.com/bogkonstantin/android_income_sms_gateway_webhook/releases) on the phone, import the file and grant SMS permission.

## Deployment

`backend/scripts/deploy.sh` builds and starts the API, PostgreSQL and the River UI with Docker Compose. See the [backend README](backend/README.md) for details. The frontend is a standard Next.js app: run `npm run build` and `npm start`, or use any Next.js host.

## Privacy

SMS that pass the OTP and promotion filter are sent to your configured LLM provider. All received SMS, including filtered ones, are stored in your database.

## Licensing

The code in `sms-gateway/server/` is a third-party project under the [Apache License 2.0](sms-gateway/server/LICENSE).
