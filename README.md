# Time-is-Money: personal finance timeline app

A personal finance application for tracking what has happened with your money and forecasting what will happen next. Designed for households and small groups who want a shared, real-time view of their finances.

## Features

- **Timeline**: Unified view of entries and expectations, filterable by account or type
- **Forecasting**: Project account balances 12 months out based on recurring expectations
- **Multi-currency**: Track any commodity (currencies, crypto, stocks, custom units)
- **Multi-user**: Real-time collaboration for households and small groups
- **Single binary**: Distributed as one self-contained executable with embedded assets

## Requirements

- Go 1.22+
- [templ](https://templ.guide/) (`go install github.com/a-h/templ/cmd/templ@latest`)
- [just](https://github.com/casey/just) command runner
- [air](https://github.com/air-verse/air) for development hot-reload (`go install github.com/air-verse/air@latest`)

## Building

```bash
# Build production binary (stripped debug symbols)
just build

# Build for all platforms (output in bin/)
just build-all

# Run tests
just test
```

The binary embeds all assets (CSS, JS, fonts) — no external files needed at runtime.

## Running

```bash
# Development (hot reload via air)
just dev

# Production
./time-is-money serve --http=0.0.0.0:8090 --dir=./pb_data
```

The app starts on port 8090 by default. The admin UI is available at `/_/`.

## Configuration

The app is configured via PocketBase settings (accessible via the admin UI at `/_/`).

For SMTP (email invitations), configure the mailer settings in the admin UI under Settings → Mail.

## Test Data

Populate a fresh database with realistic test data:

```bash
# Seed with default scale (1x)
just seed

# Seed with more data (10x, 100x, 1000x)
just seed 10
just seed 100
```

Test accounts are created with known credentials — check the seed output for login details.

## Backup

All data is stored in a single SQLite database. To back up:

```bash
cp -r pb_data/ pb_data_backup/
```

The `pb_data/` directory contains:
- `data.db` — main database
- `auxiliary.db` — PocketBase internal data
- `storage/` — uploaded files

## Health Check

The `/health` endpoint returns `{"status":"ok"}` and can be used for uptime monitoring.

## Development

```bash
# Run with hot reload
just dev

# Generate templ code after editing .templ files
templ generate

# Run tests
just test

# Clean build artifacts and database
just clean
```

The admin panel at `/_/` provides direct database access and user administration.
