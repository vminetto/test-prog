# Recrutamento & Seleção

Sistema de recrutamento com backend em Go e frontend em React + TypeScript.

## Funcionalidades

- Cadastro e login com e-mail e senha
- Sessão persistida — atualizar a página não desloga o usuário
- Listagem de vagas com busca por título, empresa ou localidade
- Candidatura a vagas (com prevenção de duplicatas)
- Publicação de novas vagas
- "Minhas vagas" — vagas publicadas pelo usuário autenticado
- "Minhas candidaturas" — candidaturas enviadas pelo usuário
- Rotas protegidas — usuário não autenticado é redirecionado para o login; usuário autenticado não acessa login/cadastro

## Tecnologias

**Backend:** Go, Gin, GORM, PostgreSQL, JWT, bcrypt
**Frontend:** React, TypeScript, Vite, styled-components, Axios, React Router v7

## Como rodar

### Pré-requisitos

- [Docker](https://www.docker.com/) e Docker Compose
- [Node.js](https://nodejs.org/) 18+
- [Go](https://golang.org/) 1.23+

### Backend (Docker)

```bash
docker compose up -d
```

Sobe o PostgreSQL e a API em `http://localhost:8080`.

### Backend (local, sem Docker)

```bash
cd backend
# Configure o .env com sua string de conexão PostgreSQL
go run ./cmd/api
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Acesse `http://localhost:5173`.

## Estrutura do projeto

```
.
├── backend/
│   ├── cmd/api/          # Entry point
│   ├── internal/
│   │   ├── auth/         # Autenticação (register, login)
│   │   ├── jobs/         # Vagas (CRUD)
│   │   └── applications/ # Candidaturas
│   ├── middleware/        # Auth JWT, CORS
│   └── pkg/              # Config, DB, JWT, response helpers
└── frontend/
    └── src/
        ├── shared/        # Infra compartilhada (API client, contextos, layout, rotas)
        ├── auth/          # Feature de autenticação
        ├── jobs/          # Feature de vagas
        └── applications/  # Feature de candidaturas
```

O backend segue arquitetura em camadas (handler → service → repository). O frontend segue Vertical Slice — cada feature é isolada com seus próprios hooks, services, pages, types e styles.

## Endpoints principais

| Método | Rota | Descrição |
|--------|------|-----------|
| POST | `/api/auth/register` | Cadastro |
| POST | `/api/auth/login` | Login |
| GET | `/api/jobs` | Listar vagas |
| POST | `/api/jobs` | Publicar vaga |
| GET | `/api/jobs/mine` | Minhas vagas |
| PUT | `/api/jobs/:id` | Atualizar vaga |
| DELETE | `/api/jobs/:id` | Remover vaga |
| POST | `/api/jobs/:id/apply` | Candidatar-se |
| GET | `/api/applications/mine` | Minhas candidaturas |