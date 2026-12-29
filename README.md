# APIs GestFin

REST API em **Go (Fiber v2 + GORM + PostgreSQL)** do projeto acadêmico **GestFin**, consumida pelo cliente Flutter Web/Android [`gestfin-frontend`](https://github.com/trabalhos-unifametro/gestfin-frontend).

- **URL de produção alvo:** `https://apigestfin.rafaelleonan.com.br/api/v1`
- **Front-end integrado:** `https://gestfin.rafaelleonan.com.br`

## Endpoints (`/api/v1`)

| Grupo | Método | Rota | Auth |
|---|---|---|---|
| Health | `GET` | `/health` e `/api/v1/health` | Pública |
| Auth | `POST` | `/auth/signin`, `/auth/generate_code`, `/auth/confirm_code` | Pública |
| Auth | `PUT` | `/auth/recover_password` | Pública |
| Usuário | `GET` | `/user/my_data` | JWT (`Bearer <token>`) |
| Usuário | `PUT` | `/user/update`, `/user/change_password`, `/user/update_by_column` | JWT (`Bearer <token>`) |

> **Escopo atual:** autenticação, recuperação de senha e gestão de perfil de usuário estão implementados. As tabelas `expenses` e `goals` já são migradas pelo GORM, enquanto seus respectivos controllers permanecem reservados para evolução futura.

## Variáveis de ambiente

Copie `.env.example` para `.env` e ajuste os valores (nunca commite segredos):

```bash
cp .env.example .env
```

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
