# API (backend)

Servidor HTTP em Go (Gin) com prefixo **`/api`**. Exige **PostgreSQL** acessível pela `DATABASE_URL`.

## Pré-requisitos

- Go 1.22+ (toolchain do `go.mod`)
- Docker (recomendado), na **raiz do repositório**:

```bash
docker compose up -d
```

Isto sobe Postgres com base `recrutamento`, utilizador e senha `postgres`, porta `5432` (alinhado ao default da `DATABASE_URL`).

## Configuração

Na pasta `backend/`:

```bash
cp .env.example .env
```

Variáveis:

| Variável       | Descrição |
| -------------- | --------- |
| `PORT`         | Porta HTTP (default `8080`) |
| `DATABASE_URL` | DSN Postgres (ex.: `postgres://postgres:postgres@localhost:5432/recrutamento?sslmode=disable`) |
| `JWT_SECRET`   | Segredo para assinar JWT (obrigatório mudar em produção) |

O ficheiro `.env` é opcional: `godotenv` carrega se existir; caso contrário usam-se os defaults do código (ver `internal/config/config.go`).

## Executar

```bash
cd backend
go mod download
go run ./cmd/server
```

Servidor: `http://localhost:8080` (ou a porta definida em `PORT`).

## Rotas (resumo)

- `POST /api/auth/register` — registo
- `POST /api/auth/login` — login
- Rotas abaixo com cabeçalho `Authorization: Bearer <token>`:
  - `GET /api/me`
  - `POST /api/jobs`, `GET /api/jobs`, `GET /api/jobs/mine`, `POST /api/jobs/:id/apply`, `GET /api/applications/mine`

Para testar rapidamente: `curl`, Postman ou o frontend com proxy para este host.
