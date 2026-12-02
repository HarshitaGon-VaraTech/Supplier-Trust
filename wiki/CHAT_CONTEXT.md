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
  Backend design                 DDD and CQRS using `@nestjs/cqrs`
  API documentation              Swagger UI and OpenAPI for the NestJS REST API
  Blockchain management engine   Go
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
-   Use one PostgreSQL database, not separate command/query databases. Keep domain rules independent of frameworks and infrastructure; use repository interfaces and dependency injection where useful.
-   Commands change state; queries retrieve authorized data. Do not introduce event sourcing, message brokers or microservices without discussion.
-   Docker Compose starts static application services. Docker Engine Go SDK dynamically provisions blockchain containers, networks and volumes. Learn the SDK incrementally during Feature 05.
-   Start on one Linux development host. This is not a production-ready or host-fault-tolerant deployment.
-   Keep Fabric authoritative for committed verification and qualification decisions and channel configuration authoritative for membership. Confirm valid commits before updating PostgreSQL read views; reconcile failed updates using transaction references.
-   Keep original documents off-chain, with restricted access. Store only authorized verification evidence on-chain; protect confidential metadata with appropriate private data collections and policies.
-   Keep Docker access and administrative endpoints private. Protect signing keys, TLS credentials and enrollment secrets. Never commit private keys or generated runtime artifacts.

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
│       └── 01_PROJECT_INITIALIZATION.md
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

-   Frontend: `src/app`, `features`, `components`, `hooks`, `lib`, `types` as needed.
-   Backend: `src/modules` with domain-oriented modules; typical module layers are `domain/`, `application/` (commands and queries), `infrastructure/`, `presentation/`. Shared configuration, database and integrations stay separate. Avoid empty layers and unnecessary abstractions.
-   Go engine: `cmd/server/` and `internal/` packages for API, configuration, Docker, Fabric, provisioning, events, health and security.
-   Chaincode: `blockchain/chaincodes/supplier-trust/` with `contract/`, `domain/`, `application/`, `ledger/`, `main.go` and its own Go module.
-   Download compatible Fabric binaries as needed. Generate network-specific artifacts dynamically; do not hardcode organization or channel directories. Store ledgers in persistent Docker volumes and protect signing material separately.
-   Centralize documentation in `wiki/` inside the main repository, not `docs/` or GitHub's separate Wiki repository.
-   Create folders progressively; use temporary `.gitkeep` files only where needed to track empty initial directories.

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

Last updated: 2026-12-02 (planning handover).

  ----------------------------------------------------------------------------------------------------------
  Document                                        Status
  ----------------------------------------------- ----------------------------------------------------------
  `PROJECT_OVERVIEW.md`                           Prepared

  `NETWORK_DESIGN.md`                             Prepared; role-based organization names agreed

  `APPLICATION_DESIGN.md`                         Prepared; DDD, CQRS and latest folder structure included

  `CHAINCODE_DESIGN.md`                           Prepared; detailed implementation deferred

  `implementation/IMPLEMENTATION_PLAN.md`         Prepared

  `implementation/01_PROJECT_INITIALIZATION.md`   Prepared
  ----------------------------------------------------------------------------------------------------------

Implementation progress: **0/44 features completed.** No setup commands, code changes or Git commits have been confirmed in this conversation.

Current feature: **01 --- Project Initialization**.

-   [ ] Phase 01 --- Initialize the Git Repository
-   [ ] Phase 02 --- Configure Git Ignore Rules
-   [ ] Phase 03 --- Create the Initial Folder Structure
-   [ ] Phase 04 --- Organize Project Documentation
-   [ ] Phase 05 --- Create the Project README

Use `main` as the initial branch; a remote GitHub repository is optional. Do not initialize NestJS, Next.js, Go, PostgreSQL, Docker or Fabric during Feature 01. Once all five phases pass verification, prepare `02_BACKEND_SETUP.md`.

## 10. Next Task

Start **Feature 01, Phase 01 --- Initialize the Git Repository** using the existing feature guide. First establish whether the developer already has a local project directory or repository. Follow the guide and explain the commands. Stop after the phase verification and wait for confirmation.

## 11. Maintaining This Context

At the end of a feature or before changing chats, update the current feature, completed phases, verified outcomes, relevant Git commits (if known), new agreed decisions, blockers and next task. Keep design details in the corresponding design documents. Do not mark work complete based only on generated instructions.

## 12. Prompt for a New Chat

> We are continuing SupplierTrust development. Read the attached CHAT_CONTEXT.md and relevant project documents. Follow our agreed architecture, folder structure and feature roadmap. Continue from the current implementation status. Explain each step simply, work on one phase at a time, verify it and wait for my confirmation before moving forward. Do not change architectural decisions without discussing them with me.

For the first development chat, attach this file, `APPLICATION_DESIGN.md`, `IMPLEMENTATION_PLAN.md` and `01_PROJECT_INITIALIZATION.md`. Attach the other design documents when relevant. Include this handover file in `wiki/` when organizing documentation in Phase 04; the original initialization guide predates this additional file.
