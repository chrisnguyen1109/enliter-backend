# Project Name

Enliter Backend

## Prerequisites

- Go 1.25
- PostgreSQL 18
- Redis 7+
- Node.js 22.20 (for dev tools)
- Air (for live reload)

## Quick Start

```bash
# 1. Clone repository
git clone <repo-url>
cd project

# 2. Setup
make setup

# 3. Configure environment
cp .env.example .env.local
# Edit .env.local with your settings

# 4. Run migrations
make migrate-up

# 5. Start development servers
make dev
```
