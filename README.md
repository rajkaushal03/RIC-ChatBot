# Non-RT RIC Documentation Copilot (POC)

A Go/Echo API and browser UI for asking questions about Non-RT RIC documentation. Chat and embeddings use Ollama; document vectors are stored and queried in ChromaDB.

## What is implemented

- `POST /api/v1/chat` embeds a question, retrieves matching document chunks when available, and sends the question and references to Ollama.
- Document upload accepts PDF, Markdown, and plain-text files, stores originals locally, chunks and embeds their text, and upserts the vectors to ChromaDB.
- Document listing and reindexing use a local JSON document index and the configured ChromaDB collection.
- Ollama playground endpoints proxy generate, chat, embed, tags, and version requests to the configured Ollama instance.
- Health reports Ollama and ChromaDB connectivity. Application/model settings are loaded from `.env` or process environment variables.

## Configuration

Edit the root `.env` file to configure the service. It currently points to the Ollama and ChromaDB instances at `172.19.24.156`.

Important settings:

| Variable | Purpose |
| --- | --- |
| `OLLAMA_BASE_URL` | Ollama server URL |
| `OLLAMA_CHAT_MODEL` | Model used for chat and generate playground requests |
| `OLLAMA_EMBED_MODEL` | Model used to embed documents and questions |
| `CHROMA_BASE_URL` | ChromaDB server URL |
| `CHROMA_TENANT`, `CHROMA_DATABASE`, `CHROMA_COLLECTION` | ChromaDB location and collection |
| `UPLOAD_DIRECTORY` | Local directory for uploaded originals |
| `DOCUMENT_INDEX_FILE` | Local JSON index of uploaded documents |
| `MAX_UPLOAD_BYTES` | Maximum allowed document size |
| `CHUNK_SIZE`, `CHUNK_OVERLAP` | Text chunking parameters |
| `DEFAULT_MAX_SOURCES`, `MAX_SOURCES` | Retrieval result count and upper bound |
| `REQUEST_TIMEOUT` | Timeout for Ollama and ChromaDB requests |

Environment variables take precedence over `.env`. Uploads and the JSON index are local to the application; back them up or mount persistent storage if needed.

## Run locally

Requires Go 1.26 or later and reachable Ollama/ChromaDB services. Ensure the configured models are available in Ollama:

```sh
ollama pull qwen2.5:3b
ollama pull nomic-embed-text
go run ./cmd
```

The API listens on `http://localhost:8080`; open that URL for the UI.

## Docker Compose

Compose starts Ollama, ChromaDB, and the application:

```sh
docker compose up --build
```

The app container connects to the Compose services by service name and persists its local files in `./data`. Ollama model files persist in the `ollama_data` volume; Chroma vectors persist in `chroma_data`. Pull models into the Compose Ollama instance once:

```sh
docker compose exec ollama ollama pull qwen2.5:3b
docker compose exec ollama ollama pull nomic-embed-text
```

## API examples

### Health and configuration

```sh
curl -i http://localhost:8080/api/v1/health
curl -i http://localhost:8080/api/v1/info
```

Health returns `UP` when both dependencies respond, otherwise `DEGRADED`, and includes an `up`/`down` state for each service.

### Chat

```sh
curl -i -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"question":"How do I onboard an O-DU?","maxSources":3}'
```

The response contains the answer, elapsed time, and document/page sources when retrieval finds indexed material. With no indexed documents, the configured chat model answers without retrieved context.

### Documents

```sh
curl -i http://localhost:8080/api/v1/documents
curl -i -X POST http://localhost:8080/api/v1/documents/upload \
  -F "file=@./document.pdf"
curl -i -X POST http://localhost:8080/api/v1/documents/reindex
```

Uploads are limited by `MAX_UPLOAD_BYTES`. If indexing fails after the file is stored, the API reports an error and the saved document remains available for a later reindex attempt.

### Ollama proxy

The playground routes forward requests to the real Ollama server:

```sh
curl -i http://localhost:8080/api/v1/ollama/api/tags
curl -i http://localhost:8080/api/v1/ollama/api/version
curl -i -X POST http://localhost:8080/api/v1/ollama/api/chat \
  -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5:3b","messages":[{"role":"user","content":"What is Non-RT RIC?"}],"stream":false}'
curl -i -X POST http://localhost:8080/api/v1/ollama/api/embed \
  -H "Content-Type: application/json" \
  -d '{"model":"nomic-embed-text","input":["Non-RT RIC documentation"]}'
```

## API definition

See [`specs/api.yaml`](specs/api.yaml) for the OpenAPI definition. Generated Go API files are under `api`.
