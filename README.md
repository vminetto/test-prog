# Recrutamento & Seleção

Sistema de **recrutamento e seleção** com backend em **Go** (Gin, GORM, PostgreSQL, JWT) e frontend em **TypeScript** (React, Vite, Axios).

## Funcionalidades

1. Cadastro (e-mail e senha)
2. Login (e-mail e senha)
3. Área logada: **Buscar vagas**, **Minhas vagas**, **Minhas candidaturas**
4. Publicação de vagas
5. Candidatura em vaga (não permite candidatar-se à própria vaga nem duplicar candidatura)
6. Busca de vagas por texto no título ou na descrição

**Sessão:** o token JWT fica em `localStorage`; ao atualizar a página a sessão é restaurada com `GET /api/me`. Utilizadores autenticados são redirecionados para o painel se tentarem aceder a `/login` ou `/register`.

**Não utiliza Next.js** — apenas React com Vite.

## Requisitos

- Go 1.22+ (conforme `backend/go.mod`; com `GOTOOLCHAIN=auto` podes usar toolchain mais recente)
- Node.js 20+
- Docker (opcional, para PostgreSQL)

## Banco de dados

Subir o PostgreSQL:

```bash
docker compose up -d
```

- Base: `recrutamento`
- Utilizador / senha: `postgres` / `postgres`
- Porta: `5432`

Variáveis do backend:

```bash
cp backend/.env.example backend/.env
```

## Backend

```bash
cd backend
go mod download
go run ./cmd/server
```

API em `http://localhost:8080` (prefixo `/api`). Mais detalhes em [backend/README.md](backend/README.md).

## Frontend

```bash
cd frontend
npm install
npm run dev
```

Interface em `http://localhost:5173` (proxy de `/api` para o backend na porta 8080).

## Tecnologias

| Camada   | Stack                                  |
| -------- | -------------------------------------- |
| Backend  | Go, Gin, GORM, PostgreSQL, JWT         |
| Frontend | TypeScript, React, Vite, Axios         |

## Arquitetura (Clean Architecture)

**Backend (Go):** 

- `internal/domain` — entidades e erros de domínio
- `internal/application/ports` — interfaces (repositórios, `PasswordHasher`, `TokenIssuer`)
- `internal/usecase` — casos de uso (`Auth`, `Jobs`, `Candidacies`) com DTOs; testes em `tests/usecase/` (pacote `usecase_test`, doubles em memória)
- `internal/adapter/persistence` — modelos GORM e repositórios
- `internal/adapter/security` — bcrypt e JWT
- `internal/adapter/httpapi` — handlers Gin, DTOs JSON e mapeamento HTTP ↔ domínio
- `cmd/server` — composição: adapters, use cases e router

**Frontend (TypeScript):** 

- `src/domain` — tipos de entidade
- `src/application/ports` e `src/application/use-cases` — contratos e orquestração
- `src/infrastructure/http` e `src/infrastructure/storage` — Axios e `localStorage`
- `src/app/createAppServices.ts` — `createDefaultAppServices()` (produção)
- `src/app/AppServicesContext.tsx` — `AppServicesProvider` e `useAppServices()` para injeção na UI e em testes
- `src/presentation` — rotas, páginas, componentes, `AuthContext`

## Estrutura de pastas (resumo)

```
backend/cmd/server/main.go
backend/internal/domain/
backend/internal/application/ports/
backend/internal/usecase/
backend/tests/usecase/
backend/internal/adapter/{persistence,security,httpapi}/
backend/internal/{server,database,middleware,config}/

frontend/tests/
frontend/src/app/
frontend/src/domain/
frontend/src/application/
frontend/src/infrastructure/
frontend/src/presentation/
```

## Testes

**Backend** (sem base de dados):

```bash
cd backend && go test ./...
```

Só os casos de uso:

```bash
cd backend && go test ./tests/usecase/...
```

**Frontend** (Vitest, stubs nos gateways):

```bash
cd frontend && npm test
```
