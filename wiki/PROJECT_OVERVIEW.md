# SupplierTrust — Project Requirements

## 1. Project Overview

SupplierTrust is a Blockchain-as-a-Service (BaaS) platform for enterprise supplier onboarding and verification. It enables buying enterprises and independent verification agencies to establish permissioned blockchain networks, verify supplier credentials and reuse trusted verification records.

The project consists of two connected components:

- **BaaS platform:** Provisions and manages Hyperledger Fabric networks.
- **Supplier application:** Handles supplier registration, document verification, enterprise approval and ongoing compliance.

## 2. Problem Statement

Enterprises must verify suppliers before approving them for procurement. Suppliers often submit the same business documents to multiple enterprises, each of which performs its own verification.

This leads to:

- Repeated verification efforts and onboarding delays.
- Inconsistent or outdated supplier information across enterprises.
- Difficulty identifying altered, expired or revoked credentials.
- Limited visibility into who verified a document and when.
- Dependence on centrally controlled verification records.

## 3. Proposed Solution

Create a permissioned blockchain network where authorized organizations can record and share supplier credential verification results.

Suppliers submit documents through the application. Independent verification agencies review them and record their findings on the blockchain. Buying enterprises reuse authorized verification records while retaining control over their own supplier approval decisions.

The BaaS platform allows administrators to provision and manage the underlying blockchain infrastructure through a web console instead of manually configuring nodes and executing Fabric commands.

Blockchain provides tamper-evident records and attributable verification decisions. It does not independently establish whether a submitted document is genuine; that remains the verifier's responsibility.

## 4. Participating Organizations and Users

| Participant | Responsibility | Blockchain representation |
| --- | --- | --- |
| Buying enterprise | Invites, evaluates and approves suppliers. | Fabric organization |
| Verification agency | Reviews credentials and records verification results. | Fabric organization |
| Supplier | Registers its business and submits credentials. | Application user with a scoped client identity |
| Consortium operator | Manages infrastructure and coordinates network governance. | Administrative role; separate Fabric organization where required |
| Compliance auditor | Reviews authorized verification and approval history. | Optional Fabric organization or authorized user |

### Initial demonstration network

Use two fictional buying enterprises and one independent verification agency to demonstrate shared verification and organization onboarding. Suppliers do not require dedicated peers or organizations. Each participating organization retains its own administrative signing credentials.

## 5. Business Workflow

1. **Network setup:** The consortium operator provisions the blockchain network and admits the initial organizations.
2. **Supplier invitation:** A buying enterprise invites a supplier to complete onboarding.
3. **Supplier registration:** The supplier creates a business profile.
4. **Document submission:** The supplier uploads required credentials, such as GST registration, incorporation and ISO certificates. The application stores the documents securely and calculates their hashes.
5. **Credential verification:** An authorized verification agency reviews the documents and records a verified or rejected result on the blockchain.
6. **Enterprise review:** The buying enterprise evaluates the verification results against its procurement requirements.
7. **Supplier approval:** The enterprise approves or rejects the supplier. Its decision is recorded separately from credential verification.
8. **Verification reuse:** Another authorized enterprise accesses existing verification records, subject to document-sharing permissions, and makes its own approval decision.
9. **Ongoing compliance:** Expired, updated or revoked credentials are identified and affected enterprises can review their supplier approvals.

## 6. Functional Requirements

### 6.1 BaaS Platform

- Create and manage blockchain networks.
- Create or import organizations and manage certificate authorities and MSPs.
- Provision and manage peers and ordering nodes.
- Create channels, add organizations and join peers to channels.
- Register and enroll blockchain identities.
- Manage chaincode installation, approval and commitment.
- Manage governance proposals and required administrator signatures.
- Track provisioning operations, node health and administrative audit logs.

### 6.2 Supplier Application

- Register suppliers and manage enterprise invitations.
- Upload and securely store supplier documents.
- Submit credentials for verification and record verification decisions.
- View and reuse authorized verification records.
- Approve, reject or suspend suppliers independently for each enterprise.
- Track credential expiry, updates and revocation.
- View supplier onboarding and verification history.

## 7. High-Level Application Architecture

```mermaid
flowchart TD
    U[Enterprise / Supplier / Verifier / Administrator] --> UI[Next.js Web Application]
    UI --> API[NestJS Backend]
    API --> DB[(PostgreSQL)]
    API --> DS[(Private Document Storage)]
    API --> GO[Go Blockchain Management Engine]
    GO --> F[Hyperledger Fabric Network]
```

| Component | Responsibility |
| --- | --- |
| Next.js | BaaS management console and supplier application interfaces. |
| NestJS | Authentication, authorization, business workflows, management APIs, background jobs and audit records. |
| PostgreSQL | Application profiles, document metadata, operation status and indexed blockchain records. |
| Private document storage | Stores original supplier documents with restricted access. |
| Go blockchain engine | Executes Fabric administrative operations, Docker provisioning and blockchain transactions. |

## 8. High-Level Blockchain Architecture

```mermaid
flowchart TD
    G[Go Blockchain Management Engine] --> P[Docker Provisioning]
    G --> A[Fabric Administration and Gateway]
    P --> O1[Buying Enterprise 1: CA / MSP / Peer]
    P --> O2[Buying Enterprise 2: CA / MSP / Peer]
    P --> O3[Verification Agency: CA / MSP / Peer]
    P --> R[Raft Ordering Service]
    A --> C[Supplier Registry Channel]
    O1 --> C
    O2 --> C
    O3 --> C
    R --> C
    C --> CC[Supplier / Credential / Qualification Chaincode]
```

- **Hyperledger Fabric 2.5.x:** Permissioned blockchain protocol.
- **Organizations and MSPs:** Define independent identity and trust domains.
- **Fabric CA:** Registers and enrolls blockchain identities.
- **Peers:** Maintain channel ledgers and execute chaincode.
- **Ordering service:** Orders transactions using Raft consensus.
- **Channels:** Provide shared ledgers with controlled organizational membership.
- **Chaincode:** Implements supplier registration, credential verification and enterprise qualification rules.
- **Docker:** Runs blockchain components with persistent storage.

Start with one shared supplier registry channel. Use private data collections where needed for confidential records. Support dynamic channel creation through the BaaS console. Detailed topology, policies and node counts will be defined in the network design document.

## 9. Application and Blockchain Integration

The NestJS backend communicates with the Go blockchain engine through an authenticated internal API. The Go engine separates infrastructure administration from business transaction execution.

| Operation | Execution path |
| --- | --- |
| Create organization, peer or channel | BaaS console → NestJS → Go → Docker / Fabric administrative tools |
| Submit or verify a credential | Supplier application → NestJS → Go → Fabric Gateway → Chaincode |
| Retrieve verification records | Supplier application → NestJS → Go → Fabric Gateway |
| Upload supplier document | Supplier application → NestJS → Private document storage |

For blockchain writes, the application confirms successful transaction commitment before marking the operation complete. Transactions use authorized participant identities; platform login alone does not grant blockchain administrative permissions.

### Data storage boundary

| On-chain | Off-chain |
| --- | --- |
| Supplier reference IDs | Full supplier profiles and contact details |
| Document hashes and credential types | Original documents and sensitive identifiers |
| Verification results and verifier identity | Application accounts and operational metadata |
| Credential validity and revocation records | Confidential supporting information |
| Enterprise qualification decisions (restricted where necessary) | Provisioning job status and application logs |

Fabric is the authoritative source for committed verification and qualification records. PostgreSQL may maintain a synchronized view for application queries. Confidential on-chain metadata must also be protected by appropriate collection or channel policies.

## 10. Technology Stack

| Layer | Technology |
| --- | --- |
| Frontend | Next.js |
| Backend | NestJS |
| Blockchain management engine and chaincode | Go |
| Blockchain | Hyperledger Fabric 2.5.x |
| Identity management | Fabric CA / MSP |
| Container management | Docker, Docker Compose, Docker Engine Go SDK |
| Database | PostgreSQL |
| Document storage | MinIO or S3 (selection pending) |
| Version control | Git |

## 11. Basic Non-Functional Requirements

- **Security:** Role-based access, TLS, protected signing keys and restricted Docker access.
- **Privacy:** Authorized document sharing and minimal sensitive information on the ledger.
- **Reliability:** Persistent storage, backups, background provisioning jobs and safe retries.
- **Governance:** Network changes must satisfy applicable Fabric policies and required signatures.
- **Auditability:** Traceable verification decisions, administrative operations and transaction outcomes.
- **Maintainability:** Keep the BaaS engine independent of supplier-specific business logic.

## 12. Initial Project Scope

The MVP will demonstrate dynamic blockchain provisioning, onboarding of a new buying enterprise, supplier document submission, manual credential verification, independent enterprise approval and authorized reuse of verification records.

The following are outside the initial scope:

- Purchase orders, payments and complete procurement management.
- Live government database or ERP integrations.
- AI-based document verification and financial risk scoring.
- Subscription billing and advanced cloud orchestration.

Use fictional organizations and sample documents for the demonstration. Production readiness will require separate security, availability and recovery testing.

## 13. Planned Design Documents

This document defines the project requirements and high-level architecture only. Detailed implementation decisions will be documented separately.

| Document | Purpose |
| --- | --- |
| `NETWORK_DESIGN.md` | Fabric topology, organizations, peers, orderers, CAs, channels, policies and provisioning. |
| `APPLICATION_DESIGN.md` | Application modules, roles, APIs, database schema, workflows and service integration. |
| `CHAINCODE_DESIGN.md` | Ledger data models, contract functions, access rules, endorsement and lifecycle management. |
