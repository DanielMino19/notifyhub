# NotifyHub

[![CI](https://github.com/DanielMino19/notifyhub/actions/workflows/ci.yml/badge.svg)](https://github.com/DanielMino19/notifyhub/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

A multi-tenant notification delivery API written in Go. Each tenant manages its own contacts and sending channels (email, SMS, WhatsApp), composes messages, and sends them to one or more targets, with a full audit trail of every delivery attempt.

## The problem

Applications that notify users across several channels tend to re-implement the same hard parts: keeping each customer's data isolated, storing provider credentials safely, not double-sending when a client retries a request, and not hammering a provider that is already failing. NotifyHub is a small service that solves those four problems behind one REST API.

## Features

- **Multi-tenant**: every contact, channel, message and credential belongs to a tenant; every query is scoped by `tenant_id`.
- **Multi-channel**: email (SMTP with TLS/STARTTLS), SMS and WhatsApp (Twilio REST API) behind a single `Dispatcher` interface.
- **Encrypted credentials**: channel credentials are encrypted with AES-256-GCM before they reach the database and are never returned by the API.
- **Idempotent sends with retry and backoff**: a re-sent message is skipped during a cooldown window; failures retry, then back off exponentially.
- **Delivery tracking**: one row per attempt (status, provider response, timestamp) per message target.
- **Paginated list endpoints** (`limit` / `offset`) and **Swagger UI** at `/swagger/index.html`.

## Architecture

```mermaid
flowchart LR
    Client([API client]) --> Fiber[Fiber HTTP router]
    Fiber --> H[Handlers<br/>validation, status codes]
    H --> S[Services<br/>business rules]
    S --> R[Repositories<br/>pgx/v5 pool]
    R --> PG[(PostgreSQL 16)]
    S --> C[crypto<br/>AES-256-GCM]
    S --> D{Dispatcher factory}
    D --> E[Email: SMTP]
    D --> T1[SMS: Twilio]
    D --> T2[WhatsApp: Twilio]
```

Code is organised by domain (`tenant`, `contact`, `channel`, `message`) under `internal/`. Each domain has the same four layers: `model` (types), `repository` (interface plus pgx implementation), `service` (business logic, depends only on the repository interface) and `handler` (Fiber handlers with Swagger annotations). Wiring happens by hand in `cmd/api/main.go`, with no DI framework.

```
cmd/api        HTTP server entry point
cmd/seed       demo data loader
internal/      config, crypto, database, dispatcher, router and the four domains
migrations/    versioned SQL (up/down)
docs/          generated Swagger spec
```

## Data model

```mermaid
erDiagram
    tenants ||--o{ contacts : has
    tenants ||--o{ channels : has
    tenants ||--o{ messages : has
    contacts ||--o{ contact_channels : "reachable via"
    channels ||--o{ channel_credentials : "encrypted secrets"
    messages ||--o{ message_targets : "sent to"
    contacts ||--o{ message_targets : receives
    channels ||--o{ message_targets : "through"
    message_targets ||--o{ delivery_attempts : "audit trail"
```

A `message_target` is a (message, contact, channel) triple. Sending a message fans out to its targets, and each target keeps its own attempt history, so one failing recipient does not affect the others. Foreign keys use `ON DELETE CASCADE`, so deleting a tenant removes all of its data. Migrations are in `migrations/` (000001 to 000008).

## API overview

All routes are prefixed with `/api`. Tenant-scoped resources live under `/api/tenants/:tenant_id/...`. The full, always-current contract is the Swagger UI.

### Tenants

| Method | Path               | Description   |
|--------|--------------------|---------------|
| POST   | `/api/tenants`     | Create tenant |
| GET    | `/api/tenants`     | List tenants  |
| GET    | `/api/tenants/:id` | Get tenant    |
| DELETE | `/api/tenants/:id` | Delete tenant |

### Contacts

| Method | Path                                                        | Description               |
|--------|-------------------------------------------------------------|---------------------------|
| POST   | `/api/tenants/:tenant_id/contacts`                          | Create contact            |
| GET    | `/api/tenants/:tenant_id/contacts`                          | List contacts (paginated) |
| GET    | `/api/tenants/:tenant_id/contacts/:id`                      | Get contact               |
| DELETE | `/api/tenants/:tenant_id/contacts/:id`                      | Delete contact            |
| POST   | `/api/tenants/:tenant_id/contacts/:id/channels`             | Add contact channel       |
| GET    | `/api/tenants/:tenant_id/contacts/:id/channels`             | List contact channels     |
| DELETE | `/api/tenants/:tenant_id/contacts/:id/channels/:channel_id` | Remove contact channel    |

### Channels

| Method | Path                                                        | Description                 |
|--------|-------------------------------------------------------------|-----------------------------|
| POST   | `/api/tenants/:tenant_id/channels`                          | Create channel              |
| GET    | `/api/tenants/:tenant_id/channels`                          | List channels (paginated)   |
| GET    | `/api/tenants/:tenant_id/channels/:id`                      | Get channel                 |
| DELETE | `/api/tenants/:tenant_id/channels/:id`                      | Delete channel              |
| POST   | `/api/tenants/:tenant_id/channels/:id/credentials`          | Add credential (encrypted)  |
| GET    | `/api/tenants/:tenant_id/channels/:id/credentials`          | List credentials (redacted) |
| DELETE | `/api/tenants/:tenant_id/channels/:id/credentials/:cred_id` | Delete credential           |

### Messages

| Method | Path                                                                | Description                         |
|--------|---------------------------------------------------------------------|-------------------------------------|
| POST   | `/api/tenants/:tenant_id/messages`                                  | Create message                      |
| GET    | `/api/tenants/:tenant_id/messages`                                  | List messages (paginated)           |
| GET    | `/api/tenants/:tenant_id/messages/:id`                              | Get message                         |
| DELETE | `/api/tenants/:tenant_id/messages/:id`                              | Delete message                      |
| POST   | `/api/tenants/:tenant_id/messages/:id/targets`                      | Add target                          |
| GET    | `/api/tenants/:tenant_id/messages/:id/targets`                      | List targets                        |
| GET    | `/api/tenants/:tenant_id/messages/:id/targets/:target_id`           | Get target                          |
| GET    | `/api/tenants/:tenant_id/messages/:id/targets/:target_id/attempts`  | List delivery attempts              |
| POST   | `/api/tenants/:tenant_id/messages/:id/send`                         | **Dispatch message** (idempotent)   |

### Pagination

All list endpoints accept `limit` (default 20, max 100) and `offset` (default 0) and return:

```json
{ "data": [], "total": 100, "limit": 20, "offset": 0 }
```

### Example

```bash
T=$(curl -s -X POST localhost:3000/api/tenants -H 'Content-Type: application/json' -d '{"name":"Acme"}' | jq -r .id)
M=$(curl -s -X POST localhost:3000/api/tenants/$T/messages -H 'Content-Type: application/json' -d '{"content":"Hello"}' | jq -r .id)
# add a target (contact + channel), then:
curl -s -X POST localhost:3000/api/tenants/$T/messages/$M/send
```

## Running locally

Requirements: Docker with Compose, and optionally Go 1.25+ to run outside a container.

```bash
cp .env.example .env
# put a real key in .env:
sed -i "s/^ENCRYPTION_KEY=.*/ENCRYPTION_KEY=$(openssl rand -hex 32)/" .env

docker compose up --build      # postgres -> migrations -> API on :3000
```

Swagger UI: http://localhost:3000/swagger/index.html

To run the API on the host instead, start only the database and apply migrations through compose, then run Go directly:

```bash
docker compose up -d postgres migrate
go run ./cmd/api
go run ./cmd/seed   # optional: demo tenants, contacts and channels
```

SMTP and Twilio credentials are only needed for real deliveries; the API starts without them and delivery attempts are recorded as failed.

## Configuration

All configuration is through environment variables (loaded from `.env` if present); see [`.env.example`](.env.example). The server refuses to start if `DATABASE_URL` is missing or `ENCRYPTION_KEY` is not 64 hex characters.

| Variable | Purpose |
|---|---|
| `DATABASE_URL` | PostgreSQL connection string |
| `PORT` | HTTP port (default `3000`) |
| `ENCRYPTION_KEY` | 32-byte AES key as 64 hex chars (`openssl rand -hex 32`) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` | Email dispatcher |
| `TWILIO_SID`, `TWILIO_TOKEN`, `TWILIO_FROM_SMS`, `TWILIO_FROM_WHATSAPP` | SMS and WhatsApp dispatchers |

## Design decisions

### Idempotency
`POST .../send` is safe to call repeatedly. For each target the service looks at its latest attempt: a success less than 5 minutes old is *skipped* (reported as `skipped`, no provider call), so a client retry or double click cannot double-send. After the cooldown a resend is allowed on purpose, because "send again" is a legitimate user action. The policy is a pure function (`decide` in `internal/message/service.go`) so it is unit-tested without a database or clock.

### Retry and backoff
Failures are retried immediately for the first 3 attempts (transient errors are common). From the 3rd consecutive failure on, the wait is `5 min x 2^(failures - 3)`, capped at 24 h, so a dead provider or a bad address is not hit in a loop. The cap also keeps the shift from overflowing on long failure streaks. Retries are driven by calls to `/send` rather than a background worker, which keeps the service stateless; a scheduler can call the endpoint, and a queue-based worker is the natural next step.

| Last attempt | Action |
|---|---|
| none | send |
| success, under 5 min ago | skip |
| success, 5 min or more ago | allow resend |
| failed, fewer than 3 attempts | retry now |
| failed, 3 or more attempts | wait `5 min x 2^(n-3)` (max 24 h) |

### Credential encryption
Provider credentials are encrypted with AES-256-GCM (authenticated encryption, random 12-byte nonce per value, stored as base64url of `nonce || ciphertext`). Tampering or a wrong key makes decryption fail rather than return garbage. List endpoints redact values entirely. The key comes from the environment, so it never lives in the database next to the data it protects. Losing the key makes stored credentials unrecoverable; there is no key rotation yet.

### Tenant isolation
Isolation is enforced in the data layer, not by convention: repository queries filter by `tenant_id` (`WHERE id = $1 AND tenant_id = $2`), and nested resources (targets, attempts, credentials) first verify that their parent message or channel belongs to the tenant in the URL. A request for another tenant's resource returns not found.

## Testing

```bash
go vet ./...
go test -race -cover ./...
```

Unit tests need no database or network and cover the core logic with table-driven cases: AES-GCM round trips, wrong-key/tampered/malformed ciphertext, the idempotency and backoff policy (cooldown boundaries, exponential growth, cap), channel-type and credential validation, config validation and the dispatcher factory. CI (`.github/workflows/ci.yml`) runs gofmt, `go vet`, `go test -race`, build and golangci-lint on every push and pull request.

## Known limitations

These are deliberate scope cuts for a portfolio project and the first things I would address for production:

- **No authentication**: the API trusts the `tenant_id` in the URL. A real deployment needs auth (for example JWT with the tenant as a claim) in front of it.
- Delivery uses the SMTP/Twilio settings from the environment; per-tenant stored credentials are encrypted and managed through the API but not yet read by the dispatchers.
- No repository-level integration tests against a real PostgreSQL (for example with testcontainers).
- Sends are synchronous and in-process; there is no queue or scheduler.

## License

[MIT](LICENSE)
