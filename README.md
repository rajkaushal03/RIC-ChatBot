# Non-RT RIC Documentation Copilot (POC)

A Go/Echo API scaffold for a future offline documentation assistant for Non-RT RIC. The intended direction is to use Ollama for local model inference and retrieval-augmented generation for documentation answers.

## Current POC status

- The API contract is defined in `specs/api.yaml`.
- Health and info return basic POC status and model details.
- Document listing returns an empty array, upload returns a mock receipt without storing the file, and reindex returns zero counts.
- `POST /chat` sends the question to the local Ollama mock chat endpoint and returns its assistant message with response time.
- The Ollama-compatible mock endpoints return fixed JSON fixtures from `services/data`. Request bodies are accepted by the HTTP routes but do not change the fixture responses.
- RAG, ChromaDB, real Ollama connectivity, document processing, and a frontend are not implemented yet.

## Run locally

Requires Go 1.26 or later.

From the project root:

```powershell
go run ./cmd
```

The API listens on `http://localhost:8080`.
The web interface is served from `http://localhost:8080/` and uses the same origin as the API.

The frontend includes the documentation chat, health/application status, document list/upload/reindex actions, and a playground for the Ollama mock endpoints. Uploads and indexing remain mock behavior; files are not persisted.

## API examples

The commands below use `curl.exe` and PowerShell-compatible quoting.

### Health and application information

```powershell
curl.exe -i http://localhost:8080/api/v1/health
curl.exe -i http://localhost:8080/api/v1/info
```

Health returns `status: UP`, `ollama: mock`, and `vectorStore: not_configured`. Info returns the application and mock model names.

### Documentation chat

```powershell
curl.exe -i -X POST http://localhost:8080/api/v1/chat `
  -H "Content-Type: application/json" `
  -d '{"question":"How do I onboard an O-DU?","maxSources":3}'
```

The response contains the mock assistant answer and `responseTimeMs`. The mock currently returns the same fixed answer for every question; `maxSources` is not used yet.

### List documents, upload, and reindex placeholders

```powershell
curl.exe -i http://localhost:8080/api/v1/documents
curl.exe -i -X POST http://localhost:8080/api/v1/documents/upload `
  -F "file=@C:\path\to\document.pdf"
curl.exe -i -X POST http://localhost:8080/api/v1/documents/reindex
```

Document listing is always empty. Upload checks for a multipart `file` and returns a mock receipt, but does not store it. Reindex returns mock status and zero indexed documents/chunks.

## Ollama mock endpoints

These routes return fixture data and do not call Ollama.

The chat service currently calls `http://localhost:8080/api/v1/ollama/api/chat` using the `llama3.2` model name. Replace that URL and model with the real Ollama endpoint and model when moving beyond the mock.

### Generate

```powershell
curl.exe -i -X POST http://localhost:8080/api/v1/ollama/api/generate `
  -H "Content-Type: application/json" `
  -d '{"model":"llama3.2","prompt":"Explain Non-RT RIC.","stream":false}'
```

### Chat

```powershell
curl.exe -i -X POST http://localhost:8080/api/v1/ollama/api/chat `
  -H "Content-Type: application/json" `
  -d '{"model":"llama3.2","messages":[{"role":"user","content":"How do I onboard an O-DU?"}],"stream":false}'
```

### Embeddings

```powershell
curl.exe -i -X POST http://localhost:8080/api/v1/ollama/api/embed `
  -H "Content-Type: application/json" `
  -d '{"model":"nomic-embed-text","input":["Non-RT RIC documentation","O-DU onboarding"]}'
```

### List mock models and version

```powershell
curl.exe -i http://localhost:8080/api/v1/ollama/api/tags
curl.exe -i http://localhost:8080/api/v1/ollama/api/version
```

The response fixtures are in `services/data`:

- `generate.json`
- `chat.json`
- `embed.json`
- `tags.json`
- `version.json`

## Docker

Build and run from the project root:

```powershell
docker build -f build/Dockerfile.in -t nonrtric-doc-copilot:0.0.1 .
docker run --rm -p 8080:8080 nonrtric-doc-copilot:0.0.1
```

## API definition

See [`specs/api.yaml`](specs/api.yaml) for the OpenAPI definition. The generated Go API files are under `api`.
