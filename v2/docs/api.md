# API Documentation

The Go backend runs on:

```text
http://localhost:8080
```

## Health

### `GET /health`

Returns a simple health response.

```text
OK
```

## CSV Upload

### `POST /api/upload`

Uploads a CSV file.

Request type: `multipart/form-data`

Field:

- `file`: CSV file

Response includes:

- `fileName`
- `filePath`
- `headers`

## Query Processing

### `POST /api/query`

Runs a natural-language question against an uploaded CSV.

Example request:

```json
{
  "query": "Which region generated the highest total revenue, excluding returned orders?",
  "csvPath": "data/uploads/example.csv",
  "useKnowledgeBase": true,
  "trainingDataIds": [],
  "llmConfig": {
    "provider": "gemini",
    "model": "gemini-2.5-flash",
    "apiKey": "YOUR_API_KEY"
  }
}
```

Response includes:

- `query`
- `sql`
- `results`
- `response`
- `knowledgeContext`

## Chat Sessions

- `GET /api/chats`
- `POST /api/chats`
- `GET /api/chats/{id}`
- `PUT /api/chats/{id}`
- `DELETE /api/chats/{id}`
- `GET /api/chats/{id}/training`
- `POST /api/chats/{id}/training`

## Training Data

- `GET /api/training/list`
- `POST /api/training/upload`
- `POST /api/training/add`
- `GET /api/training/view/{id}`
- `DELETE /api/training/delete/{id}`

Supported training data types:

- DDL schemas
- Documentation
- Question-SQL examples

## Profile And API Keys

- `GET /api/profile`
- `PUT /api/profile`
- `GET /api/apikeys`
- `POST /api/apikeys`
- `DELETE /api/apikeys/{id}`
- `PUT /api/apikeys/{id}/default`
- `POST /api/validate-api-key`

## Authentication

- `POST /api/auth/signin`
- `POST /api/auth/signup`
- `POST /api/auth/signout`
- `GET /api/auth/user`
- `GET /api/auth/oauth/url/{provider}`
- `POST /api/auth/oauth/{provider}`

## Backend Ownership

The API layer is part of the backend system led by Bommidi Nitin Reddy, with supporting backend contributions from Aakash Singh.
