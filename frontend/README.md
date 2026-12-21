# Expense Tracker Frontend

A Next.js frontend for the expense tracker application.

## Features

- Analytics dashboard with charts
- Transaction list with search, filters, editing and CSV export
- Review queue for low-confidence AI extractions
- SMS browser with manual conversion
- Trips with spending summaries
- Category list and SMS data source setup
- Dark mode, responsive layout and installable PWA

## Tech Stack

- Next.js 15 with App Router
- React 19
- TypeScript
- Tailwind CSS
- Lucide Icons
- Radix UI components
- Recharts

## Getting Started

The [backend](../backend/README.md) must be running.

1. **Install dependencies:**
   ```bash
   npm install
   ```

2. **Run the development server:**
   ```bash
   npm run dev -- -p 3001
   ```
   Port 3001 matches the backend's default `FRONTEND_URL` (CORS origin).

3. **Open your browser:**
   Navigate to [http://localhost:3001](http://localhost:3001)

Set `NEXT_PUBLIC_API_URL` in `.env.local` if the API is not at `http://localhost:8080`.

## Project Structure

```
frontend/
├── app/
│   ├── (auth)/login/      # Login page
│   ├── (dashboard)/       # Analytics, transactions, trips, review, SMS, etc.
│   ├── layout.tsx         # Root layout
│   └── manifest.ts        # PWA manifest
├── components/            # Feature components, plus ui/ (Radix UI based)
├── lib/                   # API client, auth, types, utilities
├── middleware.ts          # Redirects signed-out users to login
├── public/                # Static assets
├── next.config.ts         # Next.js configuration
├── tailwind.config.ts     # Tailwind CSS configuration
├── tsconfig.json          # TypeScript configuration
└── package.json           # Dependencies
```

## Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm start` - Start production server
- `npm run lint` - Run ESLint
