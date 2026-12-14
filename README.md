# MindK AI

[![CI](https://github.com/pitercoding/mindk-ai/actions/workflows/ci.yml/badge.svg)](https://github.com/pitercoding/mindk-ai/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Live demo](https://img.shields.io/badge/Live%20demo-Render-46E3B7?logo=render&logoColor=white)](https://mindk-ai-frontend.onrender.com/)

![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?logo=react&logoColor=61DAFB)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)
![Vite](https://img.shields.io/badge/Vite-646CFF?logo=vite&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white)
![OpenAI](https://img.shields.io/badge/OpenAI-412991?logo=openai&logoColor=white)
![Clerk](https://img.shields.io/badge/Clerk-6C47FF?logo=clerk&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white)
![Vitest](https://img.shields.io/badge/Vitest-6E9F18?logo=vitest&logoColor=white)
![GitHub Actions](https://img.shields.io/badge/GitHub%20Actions-2088FF?logo=githubactions&logoColor=white)
![Swagger](https://img.shields.io/badge/Swagger-85EA2D?logo=swagger&logoColor=black)

MindK AI is an app where you write notes, upload documents and chat with an AI assistant that answers from **your own content** instead of general knowledge.

![MindK AI dashboard](docs/screenshots/dashboard.png)

## Features

- **Notes** in Markdown, with create, edit and delete.
- **Documents** in PDF, Markdown or plain text, with text search by name or content.
- **AI chat** about your whole knowledge base or about a single note.
- **Sources** under answers that used your documents, with a relevance score. They are saved with the conversation.
- **Conversations** are kept, named after the first question, and can be renamed or deleted.
- **Sign in** with Clerk. Each user only sees their own data.
- Responsive layout with keyboard support, loading placeholders, clear error messages and confirmation dialogs.

## How the chat finds answers

In "Knowledge Base" mode:

1. When you upload a document, its text is split into small pieces and each piece is turned into an embedding (a list of numbers that represents its meaning).
2. When you ask a question, the question is turned into an embedding too, and the most similar pieces are selected.
3. Those pieces, your notes and the recent messages are sent to the model with your question.

In "Current Note" mode, the model receives the selected note and the recent messages.

![Chat answer with cited sources](docs/screenshots/chat-rag.png)

The full flow is described in [Architecture](docs/ARCHITECTURE.md).

## Try it online

[mindk-ai-frontend.onrender.com](https://mindk-ai-frontend.onrender.com/)

1. Open the link. It runs on free hosting, so the first visit after a period of inactivity can take about a minute.
2. Create an account or sign in.
3. In **All Notes**, add a note.
4. In **Documents**, upload a `.pdf`, `.md` or `.txt` file.
5. On the **Dashboard**, ask a question about what you added.

## Technologies

| Area | What is used |
| --- | --- |
| Frontend | React 19, TypeScript, Vite, React Router, `react-markdown` |
| Backend | Go, standard library `net/http` |
| Database | PostgreSQL, or SQLite for local development |
| AI | OpenAI (chat and embeddings) with a custom RAG pipeline |
| Authentication | Clerk |
| Tests | Go `testing` with testify, Vitest with Testing Library |
| CI | GitHub Actions, Dependabot |
| Hosting | Render (backend and frontend), Neon (PostgreSQL) |

## Run it locally

You need your own [OpenAI](https://platform.openai.com/) and [Clerk](https://clerk.com/) keys. None are provided in this repository.

```bash
git clone https://github.com/pitercoding/mindk-ai.git
cd mindk-ai
```

There are two ways to run the project: everything in Docker, or each service on your machine.

### Option 1: Docker

Requires [Docker](https://www.docker.com/).

```bash
cp .env.example .env              # then fill in your keys
docker compose up -d --build
```

Open `http://localhost:5173`.

| Service | Container | Address |
| --- | --- | --- |
| Frontend (Nginx) | `mindk-ai-frontend` | `http://localhost:5173` |
| Backend (Go API) | `mindk-ai-backend` | `http://localhost:8080` |
| PostgreSQL 18 | `mindk-ai-postgres` | `localhost:5433` |

```bash
docker compose ps                  # status
docker compose logs -f backend     # logs of one service
docker compose down                # stop, data is kept
docker compose down -v             # stop and delete the database
```

To start only part of the stack, name a service. Its dependencies start with it:

```bash
docker compose up -d postgres             # database only
docker compose up -d --build backend      # database and API
docker compose up -d --build frontend     # everything
```

The `.env` file must have all three keys, even to start only the database. Set `DB_PORT` there if port 5433 is taken. After changing frontend code or `VITE_CLERK_PUBLISHABLE_KEY`, rebuild with `--build`.

The Docker stack runs the backend in production mode, so Swagger is not available there.

### Option 2: without Docker

Requires [Go](https://go.dev/) 1.26 or newer and [Node.js](https://nodejs.org/) 22.

```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

Fill in your keys, then start each part in its own terminal:

```bash
# Terminal 1: API on http://localhost:8080
cd backend
go run ./cmd/api
```

```bash
# Terminal 2: app on http://localhost:5173
cd frontend
npm ci
npm run dev
```

In development mode the backend creates a SQLite database by itself, and Swagger is available at `http://localhost:8080/swagger/index.html`.

### Go backend with the Docker database

To run the API from source against PostgreSQL (Git Bash, macOS or Linux syntax):

```bash
docker compose up -d postgres
cd backend
APP_ENV=production \
DATABASE_URL=postgres://mindk:mindk_dev_password@localhost:5433/mindk \
FRONTEND_ORIGIN=http://localhost:5173 \
go run ./cmd/api
```

The API keys still come from `backend/.env`. Stop the `backend` container first, because both use port 8080.

### Open the database

With the Docker database running:

```bash
docker compose exec postgres psql -U mindk -d mindk
```

Use `\dt` to list the tables and `\q` to quit. The credentials in `docker-compose.yml` are for local use only.

### Environment variables

#### Docker (`.env`)

| Variable | Required | Notes |
| --- | --- | --- |
| `OPENAI_API_KEY` | yes | your OpenAI key |
| `CLERK_SECRET_KEY` | yes | your Clerk secret key |
| `VITE_CLERK_PUBLISHABLE_KEY` | yes | your Clerk publishable key |
| `DB_PORT` | no | host port of the database, default `5433` |

#### Backend (`backend/.env`)

| Variable | Required | Notes |
| --- | --- | --- |
| `OPENAI_API_KEY` | yes | your OpenAI key |
| `CLERK_SECRET_KEY` | yes | your Clerk secret key |
| `APP_ENV` | no | `development` (default) or `production` |
| `PORT` | no | default `8080` |
| `FRONTEND_ORIGIN` | in production | default `http://localhost:5173` in development |
| `DATABASE_PATH` | no | SQLite file in development, default `./data/mindk.db` |
| `DATABASE_URL` | in production | PostgreSQL connection string |

#### Frontend (`frontend/.env`)

| Variable | Required | Notes |
| --- | --- | --- |
| `VITE_CLERK_PUBLISHABLE_KEY` | yes | public key, included in the build |
| `VITE_API_URL` | no | default `http://localhost:8080` |

## Tests and CI

```bash
# Backend
cd backend
go test ./...

# Frontend
cd frontend
npm run lint
npm test
npm run build
```

- **Backend:** unit tests next to the code, and integration tests that run the whole API (authentication, rate limits, data isolation) on a real SQLite database. A fake replaces OpenAI.
- **Frontend:** tests for utilities, the API client, shared components, the Dashboard, Notes and Documents pages, and the chat.
- **PostgreSQL:** an extra integration suite runs when `POSTGRES_TEST_URL` is set.

Every pull request and every push to `main` runs [`ci.yml`](.github/workflows/ci.yml):

| Check | What it does |
| --- | --- |
| Backend (vet + tests) | `gofmt`, `go vet`, `go test -race` and a check that the Swagger files are up to date |
| Backend (PostgreSQL integration) | integration tests against PostgreSQL 18 |
| Backend (vulnerability check) | `govulncheck` |
| Frontend (lint + build) | lint, tests and production build |
| Backend Docker image | builds the image |
| Frontend Docker image | builds the image |

[Dependabot](.github/dependabot.yml) opens weekly pull requests for npm, Go, Docker and GitHub Actions dependencies.

## Deployment

| Part | Host | Notes |
| --- | --- | --- |
| Backend | Render, Docker web service | health check at `/health` |
| Frontend | Render, static site | built with Vite |
| Database | Neon, serverless PostgreSQL | free tier |

In production the backend needs `APP_ENV=production`, `DATABASE_URL`, `FRONTEND_ORIGIN` and the OpenAI and Clerk keys, set in the hosting dashboard. Tables are created on startup.

Use Neon's **direct** connection string (the host without `-pooler`), because the migration tool needs database locks that do not work reliably behind a pooler.

## Limits

| Item | Limit |
| --- | --- |
| Uploaded file | 10 MB, and up to 200,000 characters of text |
| Note | title up to 200 bytes, content up to 50,000 bytes |
| Chat message | 8,000 bytes |
| Chat requests | 10 per minute per user |
| Other requests | 60 per minute per user |

To control cost, each prompt includes at most 50,000 bytes of notes (newest first) and the last 10 messages.

## Troubleshooting

- **The online app does not respond at first:** the backend is waking up. Wait about a minute and refresh.
- **Chat or upload fails:** check that the OpenAI key is valid and has credit.
- **A PDF is rejected:** scanned PDFs have no extractable text.
- **Docker reports a missing variable:** fill in all keys in the root `.env` file.

## API documentation

The backend is a REST API. Swagger UI is available only in development mode.

![Swagger UI](docs/screenshots/swagger.png)

## Screenshots

### Notes

![Notes page](docs/screenshots/notes.png)

### Documents

![Documents page](docs/screenshots/documents.png)

### Mobile

![Mobile layout](docs/screenshots/mobile.png)

## Project structure

```text
mindk-ai/
├── .github/                    # CI workflow, Dependabot, pull request template
├── backend/
│   ├── cmd/api/                # entry point
│   ├── internal/
│   │   ├── handlers/           # HTTP endpoints
│   │   ├── services/           # business logic (notes, chat, documents, RAG)
│   │   ├── repository/         # database access
│   │   ├── llm/                # OpenAI client and prompt builder
│   │   ├── middleware/         # authentication, rate limit, security headers, logs
│   │   ├── migrations/         # SQLite and PostgreSQL schemas
│   │   ├── integration/        # full API tests
│   │   └── testutil/           # test server
│   ├── docs/                   # generated Swagger files
│   └── Dockerfile
├── frontend/
│   ├── public/                 # favicon, social preview image, robots.txt
│   ├── src/
│   │   ├── router/             # routes
│   │   ├── layouts/            # sidebar and header around the pages
│   │   ├── pages/              # one component per route
│   │   ├── components/         # screen parts, grouped by feature
│   │   ├── context/            # chat sessions, selection, toasts
│   │   ├── services/           # calls to the API
│   │   └── utils/              # text, limits and error messages
│   ├── Dockerfile
│   └── nginx.conf
├── docs/                       # architecture and screenshots
├── docker-compose.yml
└── README.md
```

## Possible improvements

- Open the source document from a source chip in the chat.
- Use a vector index (for example pgvector) if the number of documents per user grows a lot.
- Process large uploads in the background.

## License

This project is licensed under the **[MIT License](LICENSE)**.

## Author

**Piter Gomes** — Computer Science Student & Full-Stack Developer

[Email](mailto:piterg.bio@gmail.com) | [LinkedIn](https://www.linkedin.com/in/piter-gomes-4a39281a1/) | [GitHub](https://github.com/pitercoding) | [Portfolio](https://portfolio-pitergomes.vercel.app/)
