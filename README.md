# APIs GestFin

REST API em **Go (Fiber v2 + GORM + PostgreSQL)** do projeto acadêmico **GestFin**, consumida pelo cliente Flutter Web/Android [`gestfin-frontend`](https://github.com/trabalhos-unifametro/gestfin-frontend).

- **URL de produção alvo:** `https://apigestfin.rafaelleonan.com.br/api/v1`
- **Front-end integrado:** `https://gestfin.rafaelleonan.com.br`

## Endpoints (`/api/v1`)

| Grupo | Método | Rota | Auth |
|---|---|---|---|
| Health | `GET` | `/health` e `/api/v1/health` | Pública |
| Auth | `POST` | `/auth/signin`, `/auth/signup`, `/auth/generate_code`, `/auth/confirm_code` | Pública |
| Auth | `PUT` | `/auth/recover_password` | Pública |
| Usuário | `GET` | `/user/my_data` | JWT (`Bearer <token>`) |
| Usuário | `PUT` | `/user/update`, `/user/change_password`, `/user/update_by_column`, `/user/salary` | JWT (`Bearer <token>`) |
| Despesas | `GET`/`POST`/`PUT`/`DELETE` | `/expenses`, `/expenses/:id` | JWT (`Bearer <token>`) |
| Objetivos | `GET`/`POST`/`PUT`/`DELETE` | `/goals`, `/goals/:id` | JWT (`Bearer <token>`) |

## Variáveis de ambiente

Copie `.env.example` para `.env` e ajuste os valores (nunca commite segredos):

```bash
cp .env.example .env
```

Principais variáveis: `APP_ENV`, `PORT`, `AUTO_MIGRATE`, `AUTO_SEED`, `DATABASE_URL` (PostgreSQL/Neon com `sslmode=require`), `JWT_SECRET_KEY`, `CORS_ALLOWED_ORIGINS`, `RESEND_API_KEY`, `RESEND_FROM`, `DEMO_USER_EMAIL`, `DEMO_USER_PASSWORD`.

## Deploy no Render (Free) + Neon + Resend

O repositório inclui `render.yaml` configurado para build via `Dockerfile`:

- **Banco:** PostgreSQL no Neon (`DATABASE_URL` com `sslmode=require`, schema automático `gestfin`).
- **E-mail transacional (recuperação de senha):** integração direta HTTP com a API do **Resend** usando `RESEND_API_KEY` e `RESEND_FROM` (ex.: `GestFin <noreply-gestfin@rafaelleonan.com.br>`).
- **Seed idempotente:** cria automaticamente o usuário demo (`DEMO_USER_EMAIL` / `DEMO_USER_PASSWORD`), despesas e objetivos iniciais caso o usuário demo ainda não exista.

## Executando localmente

### Com Go

```bash
cp .env.example .env
go run main.go
```

### Com Docker Compose

```bash
cp .env.example .env
docker compose up --build -d
curl http://localhost:5005/health
```

## Transparência de uso de IA

- **Classificação:** Apoio Parcial de IA (Evolução/Refatoração/Docs)
- **Detalhes:** Estrutura original, autenticação e modelos criados manualmente pelo autor na disciplina acadêmica; correções de CORS, carregamento de variáveis de ambiente, bug de `UpdateUserByColumn` (`UserID` e mapeamento de colunas), regex de senha, pool singleton de banco, Dockerfile multi-stage, Docker Compose e documentação realizados com apoio de IA sob supervisão do autor.
