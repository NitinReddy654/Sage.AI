# Sage.AI

Sage.AI is a full-stack natural-language analytics assistant that converts plain English questions into executable SQL for uploaded CSV datasets. The system is built as a production-style, service-oriented application with a React frontend, Go orchestration API, and Python LLM microservice.

![Sage.AI Logo](./readme_assets/logo.png)

## Highlights

- Natural-language-to-SQL workflow for CSV datasets
- Multi-provider LLM configuration with per-session API key support
- Go-based orchestration pipeline for analysis, generation, validation, execution, and error handling
- Python LLM service for provider integrations and prompt-driven reasoning
- In-memory SQLite execution layer for reliable SQL over uploaded CSV files
- Chat-based user experience with persisted sessions and training-data context
- Knowledge base support for DDL, documentation, and question-SQL examples
- Authentication, profile, API key, upload, chat, and training-data API surfaces
- Focused backend and frontend tests for core workflow coverage

## Architecture

```mermaid
flowchart LR
    user[User] --> web[React Frontend]
    web --> api[Go API Server]
    api --> orch[Query Orchestrator]
    orch --> analyzer[Analyzer]
    analyzer --> generator[Generator]
    generator --> validator[Validator]
    validator --> executor[CSV SQL Executor]
    orch --> knowledge[Knowledge Manager]
    orch --> bridge[Go-Python LLM Bridge]
    bridge --> llm[Python FastAPI LLM Service]
    llm --> providers[Gemini / OpenAI / Anthropic]
    executor --> sqlite[In-Memory SQLite]
```

## Tech Stack

| Layer | Technologies |
| --- | --- |
| Frontend | React, Material UI, React Router, Jest, Cypress |
| API Server | Go, Gorilla Mux, JWT, SQLite |
| LLM Service | Python, FastAPI, Uvicorn, Gemini/OpenAI/Anthropic clients |
| Data Processing | CSV parsing, schema inference, SQL validation, in-memory SQLite execution |
| Quality | Go tests, Jest tests, Python compile checks, scoped integration tests |

## Repository Structure

```text
sage-ai/
  README.md
  v2/
    README.md
    frontend/          React application
    backend/go/        Go API server and orchestration engine
    backend/python/    Python LLM microservice
    docs/              Architecture and API notes
  readme_assets/       Project visuals and screenshots
```

Runtime data such as uploads, chats, local DB files, logs, generated builds, and local binaries is ignored by git.

## Quick Start

Install these first:

- Node.js 18 or newer
- npm, included with Node.js
- Go 1.24 or newer
- Python 3.12 recommended
- An LLM API key, such as a Gemini API key from Google AI Studio

Check your local tools:

```bash
node -v
npm -v
go version
python3 --version
```

## First-Time Setup

From the repository root:

```bash
cd path/to/sage-ai
```

Install frontend dependencies:

```bash
cd v2/frontend
npm install
cd ../..
```

Create the Python environment and install Python dependencies:

```bash
cd v2/backend/python
python3 -m venv .venv
source .venv/bin/activate
python -m pip install --upgrade pip
python -m pip install -r requirements.txt
cd ../../..
```

On Windows PowerShell, activate the Python environment with:

```powershell
.\.venv\Scripts\Activate.ps1
```

Download Go dependencies:

```bash
cd v2/backend/go
go mod download
cd ../../..
```

## Running Locally

Run the application with three Terminal windows.

### Terminal 1: Python LLM Service

```bash
cd v2/backend/python
source .venv/bin/activate
python -m uvicorn app.main:app --host 127.0.0.1 --port 8000
```

### Terminal 2: Go Backend

```bash
cd v2/backend/go
go run cmd/server/main.go
```

Optional OAuth sign-in configuration:

```bash
export GITHUB_OAUTH_CLIENT_ID="your-github-oauth-client-id"
export GOOGLE_OAUTH_CLIENT_ID="your-google-oauth-client-id"
go run cmd/server/main.go
```

These OAuth values are only required if you want the GitHub or Google sign-in buttons to generate live provider URLs. Core CSV upload and chat workflows run without them.

### Terminal 3: React Frontend

```bash
cd v2/frontend
npm start
```

Open the application:

```text
http://localhost:3000
```

Service URLs:

- Frontend: `http://localhost:3000`
- Go API: `http://localhost:8080`
- Python LLM service: `http://localhost:8000`

Stop any service with `Control + C` in its Terminal window.

## LLM Configuration

Questions require an LLM provider and API key in the chat UI.

1. Open `http://localhost:3000`.
2. Go to the chat screen.
3. Choose an LLM provider.
4. Paste your API key.
5. Select a supported model.
6. Upload a CSV file.
7. Ask a question about the dataset.

Recommended Gemini models:

- `gemini-2.5-flash`
- `gemini-2.5-pro`
- `gemini-2.0-flash`

Example prompt:

```text
Which region generated the highest total revenue, excluding returned orders?
```

## Build Commands

Build the frontend:

```bash
cd v2/frontend
npm run build
```

Build the Go backend:

```bash
cd v2/backend/go
go build -o sage-ai-server cmd/server/main.go
```

Run the compiled Go server:

```bash
./sage-ai-server
```

The Python service does not require a build step.

## Quality Checks

Focused Go workflow tests:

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

## Engineering Notes

- The Go backend owns request routing, session state, SQL validation, CSV execution, chat persistence, and API integration.
- The Python service isolates LLM provider logic from the API server, which keeps provider-specific changes out of the core backend.
- CSV files are loaded into an in-memory SQLite table named `csv_data`, allowing generated SQL to run through a real query engine.
- The validator is intentionally conservative and only allows read-only SQL.
- Runtime state is kept local for development and is excluded from git.

## Project Team

| Name | Role | Contribution Focus |
| --- | --- | --- |
| Bommidi Nitin Reddy | Lead Backend Developer | Go backend architecture, orchestration pipeline, CSV execution, API integration, LLM bridge, validation flow, backend reliability |
| Aakash Singh | Backend Developer | Authentication, backend services, provider integration, API support |
| Sudiksha Rajavaram | Frontend Developer | UI implementation, responsive pages, frontend testing, user experience polish |
| Yash Kishore | Frontend Developer | Chat interface, frontend integration, component workflows, end-to-end validation |

## Troubleshooting

### Port Already In Use

The app uses:

- `3000` for the frontend
- `8080` for the Go backend
- `8000` for the Python LLM service

If a port is already in use, stop the old process with `Control + C` and run the command again.

### Gemini API Key Errors

If the app reports an API key error:

- Make sure the key is copied completely.
- Make sure the key comes from Google AI Studio.
- Make sure the provider in the chat UI is set to Gemini.
- Use a current Gemini model such as `gemini-2.5-flash`.

### Python Install Errors

Use Python 3.12 if possible. Some pinned packages may not install cleanly on newer Python versions.

```bash
python3 --version
```
