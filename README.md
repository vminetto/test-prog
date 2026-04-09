# Recrutamento & Seleção

Sistema de recrutamento com backend em **Go** (Gin, GORM) e frontend em **TypeScript** (React, Vite, Axios).

## Requisitos do produto

1. Cadastro (e-mail e senha)
2. Login (e-mail e senha)
3. Área logada: minhas vagas / minhas candidaturas (e busca de vagas)
4. Registro de vagas
5. Candidatura em vaga
6. Busca de vagas

Sessão: ao atualizar a página o login não deve ser perdido. Utilizador autenticado não acede às rotas de login e registo.

**Não utilizar Next.js** — apenas React com Vite.

## Stack

| Camada   | Tecnologias                          |
| -------- | ------------------------------------ |
| Backend  | Go, Gin, GORM, PostgreSQL            |
| Frontend | TypeScript, React, Vite, Axios       |

## Banco de dados (PostgreSQL)

Subir o Postgres com Docker:

```bash
docker compose up -d
```

- Base: `recrutamento`
- Utilizador / senha: `postgres` / `postgres`
- Porta: `5432`

Para testar a ligação (com `psql` instalado):

```bash
psql postgresql://postgres:postgres@localhost:5432/recrutamento -c "SELECT 1"
```

## Pastas

- `backend/` — API Go (a implementar)
- `frontend/` — SPA React (a implementar)
