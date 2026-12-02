# SupplierTrust — Application Design

## 1. Overview

SupplierTrust consists of two connected application modules:

- **BaaS Console:** Create and manage blockchain networks, organizations, nodes, channels and chaincodes.
- **Supplier Console:** Register suppliers, submit documents, verify credentials and manage enterprise approvals.

Both modules use the same Next.js frontend, NestJS backend and Go blockchain engine. The blockchain topology is defined in `NETWORK_DESIGN.md`.

## 2. Technology Stack

| Component | Technology |
| --- | --- |
| Frontend | Next.js |
| Backend | NestJS (modular monolith) |
| Backend design | DDD and CQRS (`@nestjs/cqrs`) |
| API documentation | Swagger UI and OpenAPI (`@nestjs/swagger`) for the NestJS REST API |
| Blockchain engine | Go |
| Database | PostgreSQL |
| Document storage | Not Decided Yet |
| Service communication | REST API |
| Blockchain | Hyperledger Fabric 2.5.x |
| Blockchain integration | Fabric Gateway Go SDK and Fabric administrative tools |
| Infrastructure | Docker, Docker Compose, Docker Engine Go SDK |
| Version control | Git |

## 3. System Architecture

```mermaid
flowchart TD
    U[Application Users] --> UI[Next.js]
    UI --> B[NestJS Backend]
    B --> DB[(PostgreSQL)]
    B --> DS[(Private Document Storage)]
    B --> G[Go Blockchain Engine]
    G --> D[Docker Engine SDK]
    G --> A[Fabric Admin Tools and CA APIs]
    G --> GW[Fabric Gateway]
    D --> F[Hyperledger Fabric Network]
    A --> F
    GW --> F
```

Next.js provides the user interface. NestJS manages application workflows and permissions. Go performs blockchain and Docker operations. PostgreSQL stores application data, while private document storage holds original supplier documents.

## 4. Users and Roles

| User | Responsibility |
| --- | --- |
| Platform administrator (Network Operator) | Manage infrastructure and coordinate network governance. |
| Organization administrator | Manage its organization's identities and authorized administrative operations. |
| Enterprise user | Invite suppliers, review credentials and approve or reject suppliers for its enterprise. |
| Supplier user | Manage its own profile and submit credentials. |
| Verifier user | Review documents and record verification or revocation decisions. |
| Auditor | Review authorized records and audit history. |

The demonstration network uses Manufacturing Company, Retail Company, Supplier Verification Agency and Network Operator. Manufacturing Company and Supplier Verification Agency are the initial channel members; Retail Company joins later. These names are examples, not hardcoded application values.

Application users are individual accounts, not Fabric organizations. A user may have organization memberships and an authorized Fabric client or admin identity. Suppliers use scoped client identities issued by a sponsoring enterprise; this does not make them employees. Read-only users may access authorized application views without their own Fabric identity.

## 5. Frontend Design — Next.js

### BaaS Console

| Module | Purpose |
| --- | --- |
| Dashboard | Display network and operation status. |
| Networks | Create and view network environments. |
| Organizations | Create or import organizations and MSPs. |
| Certificate Authorities and Identities | Manage CAs, registration and enrollment. |
| Nodes | Create and manage peers and orderers. |
| Channels | Create channels, add organizations and join peers. |
| Chaincodes | Package, install, approve and commit chaincode. |
| Governance | View proposals and collect required approvals and signatures. |
| Operations and Audit | Track provisioning progress, node health and administrative history. |

### Supplier Console

| Module | Purpose |
| --- | --- |
| Suppliers | Register and view supplier profiles. |
| Onboarding | Manage enterprise invitations and onboarding requests. |
| Documents | Upload and access authorized supplier documents. |
| Verification | Review credentials and record verification results. |
| Qualification | Approve, reject or suspend suppliers per enterprise. |
| Compliance | Track expiry, updates and revocation. |
| History | View authorized verification and approval records. |

The frontend calls NestJS APIs only. It does not directly access Docker, Fabric, PostgreSQL or private signing keys.

## 6. Backend Design — NestJS

Use one modular NestJS application initially, organized using Domain-Driven Design (DDD) and Command Query Responsibility Segregation (CQRS).

| Module | Responsibility |
| --- | --- |
| Authentication and Authorization | Manage login, sessions, roles and permissions. |
| Network Management | Manage network, organization, CA, identity, node and channel requests. |
| Chaincode Management | Coordinate chaincode lifecycle operations. |
| Governance | Manage proposals, approvals and signature collection. |
| Operations | Track background jobs, progress, errors and retries. |
| Enterprise and Supplier | Manage business profiles and invitations. |
| Documents | Manage uploads, hashes, metadata and access permissions. |
| Verification | Coordinate credential verification and revocation. |
| Qualification | Manage enterprise-specific supplier decisions. |
| Compliance | Identify expired credentials and affected approvals. |
| Audit | Record administrative and business activities. |

NestJS validates requests, checks permissions, stores application metadata and calls the Go engine when blockchain operations are required. Chaincode remains responsible for enforcing blockchain business rules.

### API Documentation

Generate an OpenAPI specification and Swagger UI for the NestJS REST API using `@nestjs/swagger`, beginning with the backend setup and health endpoint. Maintain endpoint descriptions, request and response schemas, validation constraints, error responses and authentication requirements alongside each feature. Swagger documents the API; it does not enforce authorization. Make the documentation available during local development and disable or restrict access in deployed environments according to their access policy. The Go engine's internal REST API is separate from the NestJS specification.

### Domain-Driven Design (DDD)

Group related business rules into modules with clear responsibilities. The module list above is the initial set of boundaries; split modules further only when needed.

Use the following structure for a typical module:

```text
verification/
├── domain/          # Entities, business rules, repository interfaces
├── application/     # Commands, queries and their handlers
├── infrastructure/  # Repository implementations and external API adapters
└── presentation/    # REST controllers and request DTOs
```

The domain layer stays independent of NestJS, PostgreSQL and Fabric. Application handlers coordinate use cases through interfaces; infrastructure implements those interfaces. Chaincode remains the final authority for on-chain business rules.

### Command Query Responsibility Segregation (CQRS)

Use `@nestjs/cqrs` to separate operations that change state from operations that read state.

| Command (write) | Query (read) |
| --- | --- |
| CreatePeerCommand | GetPeerQuery |
| SubmitCredentialCommand | GetCredentialQuery |
| VerifyCredentialCommand | ListVerificationRecordsQuery |
| ApproveSupplierCommand | GetSupplierQualificationQuery |

Controllers dispatch commands through `CommandBus` and queries through `QueryBus`. Command handlers validate and coordinate writes or enqueue provisioning jobs; query handlers return authorized data without changing business state.

Use a single PostgreSQL database for application writes and read views. Separate databases, event sourcing and a message broker are not required. Use repository interfaces and dependency injection where useful; simple read queries do not need full domain entities.

## 7. Blockchain Engine Design — Go

| Module | Responsibility |
| --- | --- |
| Docker Manager | Create and manage containers, networks and volumes. |
| CA and Identity Manager | Register and enroll identities and manage certificates. |
| Organization Manager | Generate public MSP definitions. |
| Peer and Orderer Manager | Configure, provision and inspect blockchain nodes. |
| Channel Manager | Create channels, update membership and join nodes. |
| Chaincode Manager | Package, install, approve and commit chaincode. |
| Transaction Manager | Submit and evaluate transactions through Fabric Gateway. |
| Health Manager | Check node readiness and operational status. |

Go exposes an authenticated internal REST API to NestJS. Docker access and Fabric administrative operations remain isolated from the frontend. The engine uses authorized signing identities and must not bypass channel governance policies.

## 8. Database Design — PostgreSQL

The following are logical data groups, not final database tables.

| Data group | Examples |
| --- | --- |
| Users and access | Accounts, roles, organization memberships. |
| Blockchain resources | Networks, organizations, CAs, peers, orderers, channels and chaincode metadata. |
| Operations and governance | Jobs, proposals, approval status and signature references. |
| Business profiles | Enterprises, suppliers and onboarding invitations. |
| Documents | Storage references, hashes, credential types and access permissions. |
| Blockchain references | Transaction IDs and synchronized verification and qualification status. |
| Audit records | Actor, action, resource, time and outcome. |

Fabric channel configuration is authoritative for blockchain membership. Fabric ledger state is authoritative for committed verification and qualification decisions. PostgreSQL may maintain a synchronized view for application queries. Update that view only after a valid Fabric commit; use transaction IDs and reconciliation to recover if the database update fails. Queries may read this view or evaluate Fabric directly when current ledger state is required.

## 9. Document Storage

Original supplier documents are stored privately outside the blockchain. 

1. Supplier uploads a document through Next.js.
2. NestJS validates the file and calculates its SHA-256 hash.
3. The original file is stored in private document storage.
4. PostgreSQL stores the document reference and metadata.
5. The Go engine submits the authorized credential reference and hash to Fabric.

Only authorized users may retrieve original documents. Sensitive identifiers and confidential documents must not be placed on the shared ledger. Private data collection rules will be defined in `CHAINCODE_DESIGN.md`.

## 10. Service Communication

| Communication | Method |
| --- | --- |
| Next.js to NestJS | REST API over HTTPS in deployment. |
| NestJS to Go | Authenticated internal REST API. |
| NestJS to PostgreSQL | Database connection. |
| NestJS to document storage | Private storage API. |
| Go to Docker | Docker Engine Go SDK. |
| Go to Fabric | Fabric administrative tools, CA APIs and Fabric Gateway. |

### Example: Create a peer

```mermaid
sequenceDiagram
    actor Admin
    participant UI as Next.js
    participant API as NestJS
    participant GO as Go Engine
    participant D as Docker
    Admin->>UI: Request peer creation
    UI->>API: Submit request
    API->>API: Dispatch CreatePeerCommand and persist job
    API-->>UI: Return operation ID
    API->>GO: Background worker executes provisioning job
    GO->>GO: Prepare peer identity and configuration
    GO->>D: Create volume and start peer
    D-->>GO: Container status
    GO->>GO: Verify peer readiness
    GO-->>API: Operation result
    UI->>API: Request operation status (query)
    API-->>UI: Current status
```

Long-running operations use background jobs with persistent status. A simple PostgreSQL-backed worker is proposed initially. Check existing resource state before retrying and serialize channel configuration updates.

### Example: Verify a credential

1. Verifier reviews an authorized supplier document.
2. NestJS dispatches VerifyCredentialCommand; its handler validates permissions and requests a blockchain transaction.
3. Go submits the transaction using the appropriate participant identity.
4. Chaincode checks authorization and business rules.
5. Go confirms successful transaction commitment.
6. NestJS updates the application view and returns the result. Subsequent queries retrieve the authorized verification record.

A failed or pending blockchain transaction must not be displayed as a completed verification.

## 11. Authentication and Authorization

Application authentication and blockchain authorization are separate.

- NestJS authenticates users and checks their role, organization and resource permissions.
- Fabric identities and MSP policies determine blockchain permissions.
- Chaincode enforces supplier ownership, verifier authority and enterprise-specific approval rules.
- Governance operations require the actual Fabric administrator signatures specified by channel policies.
- Keep signing keys and enrollment secrets in protected storage, not Git, browser storage or unencrypted database fields.
- Restrict document access, Docker access and internal administrative endpoints.

The precise authentication mechanism and credential storage implementation will be finalized during their respective features.

## 12. Project Structure

Use a single Git repository with separate application and blockchain components.

```text
supplier-trust/
├── frontend/                  # Next.js
├── backend/                   # NestJS (DDD and CQRS)
├── blockchain/
│   ├── bin/                   # Downloaded Fabric tools
│   ├── engine/                # Go management service
│   ├── chaincodes/            # Go smart contracts
│   └── network/
│       ├── config/            # Default network settings
│       ├── templates/         # Reusable Fabric configuration
│       ├── docker/            # Blockchain container assets
│       ├── scripts/           # Network maintenance scripts
│       ├── runtime/           # Generated network artifacts
│       └── tmp/               # Temporary files
├── docker/                    # Application deployment configuration
├── scripts/                   # Project-level scripts
├── tests/                     # System integration tests
├── wiki/                      # Centralized documentation
│   ├── PROJECT_OVERVIEW.md
│   ├── NETWORK_DESIGN.md
│   ├── APPLICATION_DESIGN.md
│   ├── CHAINCODE_DESIGN.md
│   └── implementation/
│       ├── IMPLEMENTATION_PLAN.md
│       └── 01_PROJECT_INITIALIZATION.md
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

The frontend uses feature-based folders. The backend uses domain modules with the DDD and CQRS structure described in Section 6. The Go engine uses `cmd/` for its entry point and `internal/` for its packages. Each chaincode has its own Go module.

Docker Compose starts the static application services. The Go engine dynamically provisions blockchain resources using reusable templates. Generated runtime artifacts, temporary files, downloaded binaries and private credentials must not be committed to Git. Ledger data uses persistent Docker volumes; signing keys require protected storage.

All project documentation lives in `wiki/` within the main repository, with feature implementation guides in `wiki/implementation/`. The root README links to the documentation.

This is the target structure. Create folders only as their corresponding features are implemented.

## 13. Initial Scope

Start on a single Linux development host with one shared supplier registry channel. Build each feature end-to-end, with one objective per implementation phase and verification before moving forward.

The initial application supports manual credential verification, enterprise approval and authorized verification reuse. Live government integrations, payment processing, Kubernetes and multi-host automation are outside the initial scope.

