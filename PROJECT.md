# Recrutamento & Seleção

Plataforma full-stack de recrutamento e seleção de vagas, com autenticação JWT, gerenciamento de vagas e candidaturas.

---

## Tecnologias

| Camada | Tecnologia |
|---|---|
| Backend | Go 1.21 + Gin + GORM |
| Frontend | React 18 + TypeScript + Vite |
| Banco de dados | PostgreSQL 16 |
| Autenticação | JWT (golang-jwt) + bcrypt |
| Containerização | Docker + Docker Compose |

---

## Arquitetura

```
┌──────────────────────────────────────────────────────────────────┐
│                          Docker Compose                          │
│                                                                  │
│   ┌──────────────────┐       ┌──────────────────────────────┐   │
│   │    Frontend       │       │           Backend            │   │
│   │  React + Vite    │──────▶│        Go + Gin API          │   │
│   │   (porta 5173)   │ /api  │         (porta 8080)         │   │
│   └──────────────────┘       └──────────────┬───────────────┘   │
│                                             │ GORM               │
│                              ┌──────────────▼───────────────┐   │
│                              │         PostgreSQL 16         │   │
│                              │         (porta 5432)          │   │
│                              └──────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

### Estrutura de diretórios

```
test-prog/
├── docker-compose.yml
├── frontend/
│   ├── Dockerfile
│   ├── src/
│   │   ├── api/            # Cliente Axios com interceptors JWT
│   │   ├── contexts/       # AuthContext (estado global de autenticação)
│   │   ├── components/     # PrivateRoute / PublicRoute
│   │   ├── pages/          # Login, Register, Dashboard
│   │   └── types/          # Tipagens TypeScript
│   └── vite.config.ts
└── backend/
    ├── Dockerfile
    ├── main.go
    ├── config/             # Conexão com banco (GORM + PostgreSQL)
    ├── controllers/        # auth, job, application
    ├── middleware/         # JWT AuthMiddleware
    ├── models/             # User, Job, Application
    └── routes/             # Definição das rotas
```

---

## API — Endpoints

### Públicos

| Método | Rota | Descrição |
|---|---|---|
| POST | `/api/auth/register` | Cadastro de usuário |
| POST | `/api/auth/login` | Login — retorna token JWT |

### Protegidos (Bearer Token)

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/auth/me` | Perfil do usuário autenticado |
| GET | `/api/jobs` | Listar vagas (suporta `?search=`) |
| GET | `/api/jobs/:id` | Detalhes de uma vaga |
| POST | `/api/jobs` | Criar vaga |
| PUT | `/api/jobs/:id` | Editar vaga (somente dono) |
| DELETE | `/api/jobs/:id` | Remover vaga (somente dono) |
| GET | `/api/my-jobs` | Vagas criadas pelo usuário |
| POST | `/api/jobs/:id/apply` | Candidatar-se a uma vaga |
| GET | `/api/my-applications` | Candidaturas do usuário |
| GET | `/api/jobs/:id/applications` | Candidaturas recebidas (somente dono da vaga) |

---

## Modelos de dados

```
User               Job                   Application
────────────       ────────────────      ─────────────────────
id                 id                    id
email (unique)     title                 user_id  ──▶ User
password (hash)    description           job_id   ──▶ Job
created_at         company               status (pending|reviewed|
updated_at         location                        accepted|rejected)
                   salary                message
                   user_id  ──▶ User     created_at
                   created_at            updated_at
                   updated_at
```

---

## Como rodar

### Pré-requisitos

- [Docker](https://www.docker.com/) e Docker Compose instalados

### 1. Clonar o repositório

```bash
git clone <url-do-repositório>
cd test-prog
```

### 2. Subir tudo com Docker Compose

```bash
docker compose up --build
```

Isso irá:
1. Iniciar o PostgreSQL na porta `5432`
2. Compilar e iniciar o backend Go na porta `8080`
3. Compilar e iniciar o frontend React na porta `5173`

Acesse: [http://localhost:5173](http://localhost:5173)

---

### Rodar localmente (sem Docker)

#### Backend

```bash
cd backend

# Criar arquivo de variáveis de ambiente
cat > .env << EOF
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=recrutamento
JWT_SECRET=sua_chave_secreta
PORT=8080
EOF

go mod download
go run main.go
```

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

#### Banco de dados

```bash
docker run -d \
  --name postgres \
  -e POSTGRES_DB=recrutamento \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -p 5432:5432 \
  postgres:16-alpine
```

---

## Variáveis de ambiente

| Variável | Descrição | Padrão (Docker) |
|---|---|---|
| `DB_HOST` | Host do PostgreSQL | `postgres` |
| `DB_PORT` | Porta do PostgreSQL | `5432` |
| `DB_USER` | Usuário do banco | `postgres` |
| `DB_PASSWORD` | Senha do banco | `postgres` |
| `DB_NAME` | Nome do banco | `recrutamento` |
| `JWT_SECRET` | Chave secreta para assinar tokens | — |
| `PORT` | Porta do servidor Go | `8080` |

---

## Autenticação

O fluxo de autenticação utiliza JWT com validade de 24 horas:

```
1. POST /api/auth/register ou /api/auth/login
2. Backend retorna { token: "..." }
3. Frontend armazena no localStorage
4. Axios injeta automaticamente: Authorization: Bearer <token>
5. AuthMiddleware valida em todas as rotas protegidas
6. Respostas 401 redirecionam para o login
```

---

## Testes

```bash
cd backend
go test ./controllers/... -v
```
