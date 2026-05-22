# Sage.AI v2

This directory contains the active Sage.AI application: a React frontend, Go API server, and Python LLM service for natural-language querying over CSV datasets.

## System Overview

```text
React UI -> Go API / Orchestrator -> Python LLM Service -> LLM Provider
                         |
                         +-> CSV schema inference
                         +-> SQL validation
                         +-> In-memory SQLite execution
                         +-> Chat and training-data persistence
```

## Applications

| Path | Purpose |
| --- | --- |
| `frontend` | React web application |
| `backend/go` | Go API server, orchestration pipeline, CSV SQL executor |
| `backend/python` | FastAPI LLM service for Gemini/OpenAI/Anthropic calls |
| `docs` | Architecture and API notes |

## Requirements

- Node.js 18 or newer
- npm
- Go 1.24 or newer
- Python 3.12 recommended
- LLM API key, such as a Gemini key from Google AI Studio

Check your tools:

```bash
node -v
npm -v
go version
python3 --version
```

## First-Time Setup

From this `v2` directory:

```bash
cd frontend
npm install
cd ..
```

```bash
cd backend/python
python3 -m venv .venv
source .venv/bin/activate
python -m pip install --upgrade pip
python -m pip install -r requirements.txt
cd ../..
```

```bash
cd backend/go
go mod download
cd ../..
```

On Windows PowerShell, activate the Python environment with:

```powershell
.\.venv\Scripts\Activate.ps1
```

## Run Locally

Use three Terminal windows.

### Terminal 1: Python LLM Service

```bash
cd backend/python
source .venv/bin/activate
python -m uvicorn app.main:app --host 127.0.0.1 --port 8000
```

### Terminal 2: Go Backend

```bash
cd backend/go
go run cmd/server/main.go
```

Optional OAuth sign-in configuration:

```bash
export GITHUB_OAUTH_CLIENT_ID="your-github-oauth-client-id"
export GOOGLE_OAUTH_CLIENT_ID="your-google-oauth-client-id"
go run cmd/server/main.go
```

These values are only needed for GitHub or Google sign-in URL generation. The CSV upload and chat workflow does not require OAuth setup.

### Terminal 3: Frontend

```bash
cd frontend
npm start
```

Open:

```text
http://localhost:3000
```

Stop any service with `Control + C`.

## LLM Setup

Inside the chat UI:

1. Choose an LLM provider.
2. Paste your API key.
3. Select a supported model.
4. Upload a CSV.
5. Ask a question.

Recommended Gemini models:

- `gemini-2.5-flash`
- `gemini-2.5-pro`
- `gemini-2.0-flash`

Example:

```text
Which region generated the highest total revenue, excluding returned orders?
```

## Build

Frontend:

```bash
cd frontend
npm run build
```

Go backend:

```bash
cd backend/go
go build -o sage-ai-server cmd/server/main.go
./sage-ai-server
```

The Python service is run directly with Uvicorn and does not need a build step.

## Test

Frontend:

```bash
cd frontend
npm test
```

Focused Go tests:

```bash
cd backend/go
go test ./internal/orchestrator/nodes ./internal/orchestrator
```

Python syntax check:

```bash
cd backend/python
source .venv/bin/activate
python -m compileall app
```

## Project Team

| Name | Role |
| --- | --- |
| Bommidi Nitin Reddy | Lead Backend Developer |
| Aakash Singh | Backend Developer |
| Sudiksha Rajavaram | Frontend Developer |
| Yash Kishore | Frontend Developer |

## Troubleshooting

- Frontend runs on `3000`.
- Go backend runs on `8080`.
- Python LLM service runs on `8000`.
- Stop old processes with `Control + C` if a port is already in use.
- Use Python 3.12 if dependency installation fails.
- For Gemini errors, confirm the provider, model, and API key in the chat UI.
