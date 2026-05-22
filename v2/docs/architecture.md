# Architecture Overview

Sage.AI is structured as three cooperating services with clear ownership boundaries.

## Service Map

```mermaid
flowchart LR
    browser[React Frontend] --> goapi[Go API Server]
    goapi --> orchestrator[Query Orchestrator]
    orchestrator --> python[Python LLM Service]
    python --> providers[LLM Providers]
    orchestrator --> sqlite[In-Memory SQLite Executor]
    orchestrator --> knowledge[Knowledge Manager]
    goapi --> chat[Chat/Profile/API Key APIs]
```

## Frontend

The React frontend owns the user workflow:

- File upload
- Chat sessions
- LLM provider selection
- API key entry
- Query result rendering
- Training data management UI

## Go Backend

The Go service owns the application backend:

- HTTP routing and middleware
- CSV upload handling
- Query orchestration
- Schema inference
- SQL validation
- CSV-backed SQL execution
- Chat persistence
- Profile and API key endpoints

The orchestration pipeline runs through:

1. Analyzer
2. Generator
3. Validator
4. Executor

## Python LLM Service

The Python service isolates provider-specific LLM logic. It handles:

- Query analysis prompts
- SQL generation prompts
- Knowledge-aware generation
- Provider client configuration
- Gemini, OpenAI, Anthropic, and Mistral integration points

## Data Execution

Uploaded CSV files are loaded into an in-memory SQLite table named `csv_data`. This gives generated SQL a real execution engine while keeping the development workflow lightweight.

## Leadership

Bommidi Nitin Reddy led the backend implementation, including the Go orchestration flow, API integration, CSV execution path, validation behavior, and LLM bridge work.
