# SupplierTrust --- Chat Context

## 1. Purpose

This is a living handover document for continuing SupplierTrust development in a new AI conversation. Read it together with the relevant project documents. It summarizes agreed decisions and progress; the design documents remain the source of truth for detailed requirements. If documents conflict, ask before changing an agreed decision.

## 2. Project Background

SupplierTrust is a Blockchain-as-a-Service (BaaS) platform for enterprise supplier onboarding and verification, inspired by IBM Blockchain Platform and Trust Your Supplier. The primary engineering goal is a reusable blockchain management platform; supplier verification is its industry use case. It is a portfolio project, not an existing commercial deployment.

Buying enterprises often repeat supplier credential verification. Suppliers submit documents, independent verifiers record their findings, and authorized enterprises reuse verification evidence while making their own approval decisions. Blockchain makes committed records tamper-evident; it does not establish document authenticity by itself.

The application has two connected consoles: BaaS Console (network provisioning and administration) and Supplier Console (registration, documents, verification, qualification and compliance).

## 3. Agreed Technology Stack

  Component                      Technology
  ------------------------------ ----------------------------------------------
  Frontend                       Next.js
  Backend                        NestJS modular monolith
  Backend design                 DDD and logical CQRS using `@nestjs/cqrs`
  API documentation              Swagger UI and OpenAPI for the NestJS REST API
  Package manager                Yarn
  ORM                            TypeORM 0.3.x
  Blockchain management engine   Go, standard `net/http`
  Chaincode                      Go
  Blockchain                     Hyperledger Fabric 2.5.x
  Identity                       Fabric CA / MSP
  Consensus                      Raft
  Peer state database            LevelDB
  Channel management             Channel Participation API, no system channel
  Transaction integration        Fabric Gateway Go SDK
  Infrastructure                 Docker, Docker Compose, Docker Engine Go SDK
  Application database           PostgreSQL
  Background jobs                PostgreSQL-backed worker
  Service communication          REST APIs
  Document storage               Not Decided Yet
  Version control                Git

Pin compatible dependency and Fabric patch versions during implementation. Document storage is to be selected during Feature 31.

## 4. Architecture Decisions

-   Document the NestJS REST API with Swagger/OpenAPI starting in Feature 02; maintain endpoint schemas, responses and security requirements as features are implemented. Restrict or disable documentation access in deployed environments according to their access policy.
-   Next.js communicates only with NestJS. NestJS handles application authorization, business workflows, CQRS handlers, metadata and jobs. Go exposes an authenticated internal REST API for Docker provisioning, Fabric administration and transactions.
-   Use logical CQRS only: separate command/query handlers and buses, sharing one PostgreSQL database, tables and application DataSource. No physical read/write separation. Use TypeORM migrations; keep automatic schema synchronization disabled. Keep domain rules independent of frameworks and infrastructure; use repository interfaces and dependency injection where useful.
-   Commands change state; queries retrieve authorized data. Queries may select DTO fields directly without reconstructing domain entities. Use transactions for related PostgreSQL writes; PostgreSQL transactions cannot span Fabric commits. Keep persistence entities independent of domain entities. Do not introduce event sourcing, message brokers or microservices without discussion.
-   Docker Compose starts static application services. Docker Engine Go SDK dynamically provisions blockchain containers, networks and volumes. Learn the SDK incrementally during Feature 05.
-   Start on one Linux development host. This is not a production-ready or host-fault-tolerant deployment.
-   Keep Fabric authoritative for committed verification and qualification decisions and channel configuration authoritative for membership. Confirm valid commits before updating PostgreSQL read views; reconcile failed updates using transaction references.
-   Keep original documents off-chain, with restricted access. Store only authorized verification evidence on-chain; protect confidential metadata with appropriate private data collections and policies.
-   Keep Docker access and administrative endpoints private. Protect signing keys, TLS credentials and enrollment secrets. Never commit private keys or generated runtime artifacts.

-   Go is an infrastructure management service, not a second business backend. It does not access application PostgreSQL directly. Use idiomatic Go, concrete implementations and explicit constructor wiring where useful, not DDD/CQRS or framework-style layers in Go. Use standard `net/http`, `encoding/json`, `log/slog`, `context`, `testing` and `httptest`.
-   NestJS Swagger decorators belong in presentation code; document endpoint schemas and errors, and add authentication documentation when implementing authentication. Swagger is development-only by default. The internal Go REST contract is documented in its guide initially, without a new Swagger dependency.

## 5. Blockchain Network

  Organization                   MSP ID              Role
  ------------------------------ ------------------- ----------------------
  Manufacturing Company          `ManufacturerMSP`   Buying enterprise
  Retail Company                 `RetailerMSP`       Buying enterprise
  Supplier Verification Agency   `VerifierMSP`       Independent verifier
  Network Operator               `OrdererMSP`        Ordering service

Use these role-based names consistently in demonstrations and documentation; do not hardcode them in the platform.

-   Start with Manufacturing Company and Supplier Verification Agency on `supplier-registry`. Add Retail Company later to demonstrate dynamic membership.
-   Initial application topology: two organizations and two peers; after onboarding: three organizations and three peers. One ordering organization operates three Raft orderers. CA servers: three initially, four after onboarding, assuming the later organization's infrastructure is provisioned at onboarding. Separate enrollment and TLS CA instances may share a server in development.
-   Suppliers are application users with scoped Fabric client identities from sponsoring enterprises, not separate peer organizations. Auditors may be authorized read-only users.
-   Application users, organization membership, application roles and Fabric signing identities are distinct. Preserve independent organization administrative signing authority; platform login does not grant Fabric administration rights.
-   Channel updates require actual signatures under existing Fabric policies. Majority is the initial application policy; verify actual policies during implementation. Chaincode business authorization is separate from endorsement.
-   Use one business chaincode package, `supplier-trust`, containing Supplier, Credential and Qualification contracts. Deploy a simple test chaincode first. See `CHAINCODE_DESIGN.md` for detailed rules and private data design.

## 6. Repository Structure

Use one Git monorepo. This is the target structure, not a list of folders to create immediately.

``` text
supplier-trust/
├── frontend/
├── backend/
├── blockchain/
│   ├── bin/
│   ├── engine/
│   ├── chaincodes/
│   └── network/
│       ├── config/
│       ├── templates/
│       ├── docker/
│       ├── scripts/
│       ├── runtime/
│       └── tmp/
├── docker/
├── scripts/
├── tests/
├── wiki/
│   ├── PROJECT_OVERVIEW.md
│   ├── NETWORK_DESIGN.md
│   ├── APPLICATION_DESIGN.md
│   ├── CHAINCODE_DESIGN.md
│   ├── CHAT_CONTEXT.md
│   └── implementation/
│       ├── IMPLEMENTATION_PLAN.md
│       ├── 01_PROJECT_INITIALIZATION.md
│       ├── 02_BACKEND_SETUP.md
│       ├── 03_DATABASE_SETUP.md
│       └── 04_BLOCKCHAIN_ENGINE_SETUP.md
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

-   Frontend: `src/app`, `features`, `components`, `hooks`, `lib`, `types` as needed.
-   Backend: `src/modules` with domain-oriented modules; typical module layers are `domain/`, `application/` (commands and queries), `infrastructure/`, `presentation/`. Shared configuration and integrations stay separate; the implemented database configuration lives under `src/configurations/database/` and migrations under `src/migrations/`. Avoid empty layers and unnecessary abstractions.
-   Go engine: `cmd/server/` and `internal/` packages for API, configuration, Docker, Fabric, provisioning, events, health and security.
-   Chaincode: `blockchain/chaincodes/supplier-trust/` with `contract/`, `domain/`, `application/`, `ledger/`, `main.go` and its own Go module.
-   Download compatible Fabric binaries as needed. Generate network-specific artifacts dynamically; do not hardcode organization or channel directories. Store ledgers in persistent Docker volumes and protect signing material separately.
-   Centralize documentation in `wiki/` inside the main repository, not `docs/` or GitHub's separate Wiki repository.
-   Create folders progressively; use temporary `.gitkeep` files only where needed to track empty initial directories.

### 6.1 Implemented backend conventions (Feature 03)

The developer's revised `03_DATABASE_SETUP.md` supersedes earlier proposed paths. Preserve these conventions in subsequent guides:

```text
backend/
├── src/
│   ├── configurations/
│   │   ├── environment.config.ts
│   │   └── database/
│   │       ├── postgres.config.ts
│   │       ├── database.module.ts
│   │       └── data-source.ts
│   ├── migrations/
│   │   ├── dba/
│   │   └── seeds/
│   ├── modules/health/
│   ├── app.module.ts
│   └── main.ts
├── test/
│   ├── app.e2e-spec.ts
│   └── database.e2e-spec.ts
├── package.json
└── yarn.lock
```

- Repository-root `.env` and `.env.example` are shared; never commit actual secrets. `environment.config.ts` exports `parseEnvironment()` and `loadEnvironmentConfiguration()` using dotenv with explicit process variables taking precedence. `main.ts` loads configuration before creating NestJS.
- Database variables: `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_SYNCHRONIZE`, `POSTGRES_MIGRATIONS_RUN`. Both boolean settings default to false; keep synchronization false. Startup migrations are optional locally; production policy is deferred.
- `databaseOptions()` in `postgres.config.ts` is shared by NestJS and the standalone TypeORM DataSource. Credentials are required when configuring the connection. Persistence entities match `modules/**/*.orm-entity{.ts,.js}`; schema migrations match `migrations/dba/*{.ts,.js}`. Seeds are excluded; define a separate seed workflow when needed. No `_base.ts` without a concrete purpose.
- Yarn scripts: `migration:generate`, `migration:show`, `migration:run`, `migration:revert`, using `typeorm-ts-node-commonjs` and `src/configurations/database/data-source.ts`. Review generated SQL; never rewrite migrations applied to shared environments.
- Native local PostgreSQL; developer uses VS Code PostgreSQL extension. No business tables yet. The temporary migration verification table is rolled back and its migration removed according to the guide.
- Database integration test executes `SELECT 1 AS value`; existing app e2e tests require PostgreSQL. Introduce an isolated test database before write tests. NestJS `GET /health` checks responsiveness, not database readiness. Swagger UI `/api/docs`, JSON `/api/docs-json`.
- Yarn is agreed; Yarn Classic 1.22.x, Node.js 24 LTS, NestJS 11 and PostgreSQL 17 were proposed baselines, not independently confirmed installed versions. Check actual versions and lockfiles.

### 6.2 Planned Go engine structure (Feature 04)

```text
blockchain/engine/
├── cmd/server/main.go
├── internal/
│   ├── api/
│   │   ├── router.go
│   │   ├── response.go
│   │   └── router_test.go
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   ├── health/handler.go
│   └── security/
│       ├── auth.go
│       └── auth_test.go
└── go.mod
```

- `cmd/server` wires dependencies and owns server lifecycle; `api` handles HTTP routing and JSON responses; `config` validates settings; `health` implements health handling; `security` authenticates service requests. Tests live alongside packages.
- Accepted guide proposes module `supplier-trust/engine`, loopback `127.0.0.1:8081`, `GET /health` protected by bearer token, `ENGINE_PORT` and `ENGINE_API_TOKEN` in existing root environment files. Go reads process environment variables; no dotenv dependency. Generate a strong unique token, never commit or print it. Source only trusted shell-compatible environment files, otherwise export engine variables separately.
- Standard library only in Feature 04; use a supported Go release (at least 1.22 for method-aware routing), HTTP timeouts, graceful shutdown, structured logs and constant-time token comparison. Local bearer authentication is not a substitute for deployment transport security or Fabric governance.
- Add `docker`, `fabric`, `provisioning`, `events` and other packages only as needed. No direct database access, generic utility packages, speculative interfaces, DI frameworks or unnecessary worker pools. Docker SDK integration belongs to Feature 05.

## 7. Development Methodology and User Preferences

The developer is learning these technologies and wants to understand each implementation step. Keep explanations, architecture and Markdown documents clean, minimal and beginner-friendly.

1.  Follow the ordered feature roadmap in `wiki/implementation/IMPLEMENTATION_PLAN.md`.
2.  Use Stage → Feature → Phase → Steps → Verification → Git commit.
3.  Each feature has its own numbered Markdown guide. Create it when the feature is ready, not all guides upfront.
4.  Each phase has exactly one measurable objective. Explain why it is needed before showing steps or commands.
5.  Work on only one phase at a time. Wait for the developer to confirm successful verification before moving forward.
6.  Suggest a meaningful Git commit after each completed phase where applicable.
7.  After the foundation, implement features vertically across the relevant layers (database, Go, NestJS, Next.js). Not every feature requires every layer.
8.  Include validation, authorization, error handling, basic logging, audit records and testing as relevant features are built.
9.  Do not introduce new dependencies, architecture changes or advanced infrastructure without discussing the need first. Avoid Kubernetes, Terraform, Temporal, Vault, Argo CD and Prometheus/Grafana as initial requirements; their responsibilities still need appropriate simple solutions.
10. Do not claim commands, tests or commits have succeeded unless verified. Do not modify unrelated files or sections when editing documentation.

11. The developer is building a Go blockchain engine for the first time. Explain each package, file and function and introduce Go concepts at the point of use. Prefer industry-aligned, idiomatic code and folder conventions, concrete implementations before abstractions, and simplicity without sacrificing security or tests.

## 8. Implementation Roadmap

The master plan contains 44 items in eight stages. Use its exact feature order, dependencies and milestones rather than inventing a new roadmap.

  Stage   Features   Focus
  ------- ---------- --------------------------------------
  01      01--07     Project foundation
  02      08--10     Authentication and authorization
  03      11--17     Blockchain infrastructure management
  04      18--22     Channel management
  05      23--27     Chaincode management
  06      28--36     Supplier onboarding and verification
  07      37--41     Platform operations
  08      42--44     Deployment

## 9. Current Progress

Last updated: 2026-12-03.

Implementation progress: **3/44 features completed (6.8%)**; Stage 01: **3/7 completed (42.9%)**. Completion is based on developer confirmation; local repository, exact installed versions, test output and commit hashes have not been independently inspected.

| Feature | Status |
| --- | --- |
| 01 — Project Initialization | Completed; all five phases confirmed |
| 02 — Backend Setup | Completed; all six phases confirmed |
| 03 — Database Setup | Completed; all five phases confirmed using developer-revised guide |
| 04 — Blockchain Engine Setup | Guide prepared and accepted; implementation not confirmed started |
| 05 — Docker Integration | Pending |
| 06 — Frontend Setup | Pending |
| 07 — Background Job Management | Pending |

Existing design documents (`PROJECT_OVERVIEW.md`, `NETWORK_DESIGN.md`, `APPLICATION_DESIGN.md`, `CHAINCODE_DESIGN.md`) and `IMPLEMENTATION_PLAN.md` were prepared previously. The guides for Features 01–04 have been prepared. The revised Feature 03 guide is authoritative for implemented database conventions. Other design documents may still need synchronization with these decisions; no changes to them are implied by this handover.

### Completed phases

- Feature 01: Git repository, ignore rules, initial folder structure, documentation, README.
- Feature 02: development environment, NestJS initialization, module structure, CQRS, Swagger, final verification.
- Feature 03 (revised): database environment variables, TypeORM dependencies, database module and connection, migrations, database integration verification. Existing PostgreSQL installation is a prerequisite rather than a separate phase.

### Current feature: 04 — Blockchain Engine Setup

- [ ] Phase 01 — Verify the Go Development Environment
- [ ] Phase 02 — Initialize the Go Module
- [ ] Phase 03 — Establish the Initial Engine Structure
- [ ] Phase 04 — Configure Environment Variables
- [ ] Phase 05 — Implement the Internal REST API Server
- [ ] Phase 06 — Protect the Internal API
- [ ] Phase 07 — Verify the Blockchain Engine Foundation

The assistant previously reported isolated compilation, configuration/authentication/routing tests, `go vet` and build passing with Go 1.23.2 after correcting an unused import in the guide. This is not verification of the developer's local implementation or a recommendation to install that old Go version. No local completion or commit is confirmed for Feature 04.

## 10. Next Task

Start **Feature 04, Phase 01 — Verify the Go Development Environment** using `wiki/implementation/04_BLOCKCHAIN_ENGINE_SETUP.md`. Confirm the guide is saved and inspect the installed Go version. Explain commands and concepts, verify one phase at a time, and wait for developer confirmation. Do not initialize Docker or Fabric in Feature 04. Once all seven phases are confirmed, record any implementation changes and prepare `05_DOCKER_INTEGRATION.md` (Feature 05 — Docker Integration). Do not skip Features 06 and 07 or change the roadmap.

## 11. Maintaining This Context

At the end of a feature or before changing chats, update the current feature, completed phases, verified outcomes, relevant Git commits (if known), new agreed decisions, blockers and next task. Keep design details in the corresponding design documents. Do not mark work complete based only on generated instructions.

## 12. Prompt for a New Chat

> We are continuing SupplierTrust development. Read the attached CHAT_CONTEXT.md and relevant project documents. Follow our agreed architecture, folder structure and feature roadmap. Continue from the current implementation status. Explain each step simply, work on one phase at a time, verify it and wait for my confirmation before moving forward. Do not change architectural decisions without discussing them with me.

For the next development chat, attach this file, `APPLICATION_DESIGN.md`, `IMPLEMENTATION_PLAN.md`, the developer-revised `03_DATABASE_SETUP.md` and the latest `04_BLOCKCHAIN_ENGINE_SETUP.md`. Attach `02_BACKEND_SETUP.md` and other design documents when relevant. Keep this handover at `wiki/CHAT_CONTEXT.md`. Use actual implementation files and confirmed developer changes when older design examples differ; discuss conflicts before changing architecture.
