# Development Guide

This guide summarizes the day-to-day commands for working on Sage.AI v2.

## Setup

Frontend:

```bash
cd v2/frontend
npm install
```

Python:

```bash
cd v2/backend/python
python3 -m venv .venv
source .venv/bin/activate
python -m pip install --upgrade pip
python -m pip install -r requirements.txt
```

Go:

```bash
cd v2/backend/go
go mod download
```

## Run

Python LLM service:

```bash
cd v2/backend/python
source .venv/bin/activate
python -m uvicorn app.main:app --host 127.0.0.1 --port 8000
```

Go backend:

```bash
cd v2/backend/go
go run cmd/server/main.go
```

Frontend:

```bash
cd v2/frontend
npm start
```

## Build

Frontend:

```bash
cd v2/frontend
npm run build
```

Go backend:

```bash
cd v2/backend/go
go build -o sage-ai-server cmd/server/main.go
```

## Tests

Focused Go tests:

```bash
cd v2/backend/go
go test ./internal/orchestrator/nodes ./internal/orchestrator
```

Frontend tests:

```bash
cd v2/frontend
npm test
```

Python syntax check:

```bash
cd v2/backend/python
source .venv/bin/activate
python -m compileall app
```

## Code Quality Expectations

- Keep public docs current with run/build commands.
- Keep runtime data out of git.
- Prefer small, focused backend changes around the orchestration pipeline.
- Validate generated SQL before execution.
- Keep frontend debug logging out of committed code.

## Team Roles

- Bommidi Nitin Reddy: Lead Backend Developer
- Aakash Singh: Backend Developer
- Sudiksha Rajavaram: Frontend Developer
- Yash Kishore: Frontend Developer
