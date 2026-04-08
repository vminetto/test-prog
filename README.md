# Recrutamento & Seleção

Sistema de Recrutamento & Seleção com backend em Go e frontend em React + TypeScript.

## Tecnologias

**Backend:** Go · Gin · GORM · PostgreSQL  
**Frontend:** React · TypeScript · Vite · Axios

---

## Pré-requisitos

- [Go](https://go.dev/dl/) v1.21 ou superior
- [Node.js](https://nodejs.org/) v18 ou superior
- [PostgreSQL](https://www.postgresql.org/download/) rodando localmente

---

## Configuração do banco de dados

Crie o banco no PostgreSQL antes de rodar o backend:

```sql
CREATE DATABASE recrutamento;
```

As tabelas são criadas automaticamente ao iniciar o servidor.

---

## Rodando o backend

```bash
cd backend

# Windows (CMD)
set DB_PASSWORD=sua_senha && go run main.go

# Windows (PowerShell)
$env:DB_PASSWORD="sua_senha"; go run main.go

# Linux / Mac
DB_PASSWORD=sua_senha go run main.go
```

O servidor estará disponível em **http://localhost:8080**.

### Variáveis de ambiente

| Variável | Padrão | Descrição |
|---|---|---|
| `DB_HOST` | `localhost` | Host do PostgreSQL |
| `DB_PORT` | `5432` | Porta do PostgreSQL |
| `DB_USER` | `postgres` | Usuário do banco |
| `DB_PASSWORD` | `postgres` | Senha do banco |
| `DB_NAME` | `recrutamento` | Nome do banco |
| `JWT_SECRET` | `secret-key-change-in-production` | Chave secreta do JWT |

---

## Rodando o frontend

```bash
cd frontend/test-frontend
npm install
npm run dev
```

A aplicação estará disponível em **http://localhost:5173**.

---

## Rotas da API

### Autenticação (públicas)

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/auth/register` | Cadastro de usuário |
| `POST` | `/api/auth/login` | Login, retorna token JWT |

### Vagas (requer autenticação)

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/jobs?search=termo` | Listar vagas (busca opcional) |
| `POST` | `/api/jobs` | Criar nova vaga |
| `GET` | `/api/my-jobs` | Minhas vagas publicadas |

### Candidaturas (requer autenticação)

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/applications` | Candidatar-se a uma vaga |
| `GET` | `/api/my-applications` | Minhas candidaturas |

---

## Telas do sistema

| Rota | Descrição |
|---|---|
| `/register` | Cadastro de novo usuário |
| `/login` | Login com email e senha |
| `/` | Home — Minhas Vagas e Minhas Candidaturas |
| `/jobs` | Busca de vagas com opção de candidatura |
| `/jobs/new` | Publicar nova vaga |
