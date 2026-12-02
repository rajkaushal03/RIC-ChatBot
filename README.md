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

## Run the complete stack with Docker Compose

Choose this option when Ollama and ChromaDB are not already running. Compose starts the published app image, Ollama, and ChromaDB on a private Docker network. The app connects to the Ollama and ChromaDB containers using the service names `ollama` and `chromadb`; no service IP addresses need to be configured. Compose also downloads the configured Ollama models before starting the app. First-time model downloads can take several minutes and require sufficient disk space.

1. docker compose down

   

2. Check that `VERSION=1.0.0` in `.env` matches a version published to Docker Hub.
3. Pull the images and start the services:

   ```sh
   docker compose down
   docker compose pull
   docker compose up -d
   docker compose logs -f ollama-chat-model ollama-embed-model app
   docker compose exec ollama ollama list
   ```

4. Wait for model downloads and check the app logs:

   ```sh
   docker compose ps
   docker compose logs -f ollama-models app
   ```

5. Open `http://localhost:8080` and check connectivity:

   ```sh
   curl http://localhost:8080/api/v1/health
   ```

Application data, ChromaDB data, and Ollama models are stored in named Docker volumes and persist across restarts. Stop the stack with `docker compose down`. **`docker compose down -v` deletes the persistent volumes and their data.**

To update to a newly published app version, change `VERSION` in `.env` and run:

```sh
docker compose pull app
docker compose up -d app
```

## Run only the published app image

Choose this option when Ollama and ChromaDB are already running on machines reachable from the Docker host. The app image contains the backend and frontend, but does not contain Ollama, ChromaDB, or your `.env` configuration. Set their reachable addresses in the runtime `.env`; do not use `localhost` unless the service is running inside the app container itself.

1. Create a runtime config from the example:

   ```sh
   cp .env.example .env
   ```

2. Edit `.env` and set the service URLs and image version. For example:

   ```env
   VERSION=1.0.0
   OLLAMA_BASE_URL=http://192.168.1.50:11434
   OLLAMA_CHAT_MODEL=qwen2.5:3b
   OLLAMA_EMBED_MODEL=nomic-embed-text
   CHROMA_BASE_URL=http://192.168.1.60:8000
   ```

   Replace the example IP addresses with the actual Ollama and ChromaDB addresses reachable from the Docker host. Ensure both models are available on that Ollama server.

3. Pull and run the published image. Docker Hub login is needed for private repositories; a public image can be pulled without logging in.

   ```sh
   docker pull swkausha2002/nonrtric-doc-copilot:1.0.0
   docker run -d \
     --name ric-chatbot \
     --restart unless-stopped \
     -p 8080:8080 \
     --env-file .env \
     -v ric_chatbot_data:/app/data \
     swkausha2002/nonrtric-doc-copilot:1.0.0
   ```

4. Check the container logs and service health:

   ```sh
   docker logs -f ric-chatbot
   curl http://localhost:8080/api/v1/health
   ```

Open `http://localhost:8080` for the UI. The named `ric_chatbot_data` volume preserves uploaded documents and the document index across container replacement. To update the image, pull the new version, remove the old container, and start the new version with the same `.env` and volume:

```sh
docker pull swkausha2002/nonrtric-doc-copilot:1.0.1
docker rm -f ric-chatbot
docker run -d \
  --name ric-chatbot \
  --restart unless-stopped \
  -p 8080:8080 \
  --env-file .env \
  -v ric_chatbot_data:/app/data \
  swkausha2002/nonrtric-doc-copilot:1.0.1
```

## Build and publish the application image

The image contains the compiled backend and frontend only. It does **not** contain `.env`; pass configuration when the container starts. This lets you build an image once and use it with different runtime settings.

Set `DOCKERHUB_USERNAME`, `IMAGE_NAME`, and `VERSION` in `build/version.mk`, or override them on a `make` command. Authenticate with Docker Hub once using `docker login`; credentials are not stored in the repository. Make the Docker Hub repository public if your friend should be able to pull the image without logging in.

```sh
make help
make image-build
make image-run
make image-push
```

`make image-push` builds the image and pushes both `DOCKERHUB_USERNAME/IMAGE_NAME:VERSION` and the mutable `:latest` tag. To release a new version:

```sh
make publish VERSION=0.0.2
```

For a Compose deployment, share `docker-compose.yml` and `.env.example` with your friend. For an app-only deployment, share the published image name and tag and help them set the external service URLs in their runtime `.env`.

Other targets include `make build`, `make run`, `make swagger`, `make image-pull`, `make container` (alias for `make image-run`), and `make clean`. Use a private Docker Hub repository if the application image should not be public.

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
