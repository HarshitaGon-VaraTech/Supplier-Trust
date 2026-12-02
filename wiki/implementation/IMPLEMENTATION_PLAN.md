# SupplierTrust — Implementation Plan

## 1. Purpose

This is the master roadmap for building the Supplier Onboarding and Verification BaaS platform. Follow the features in order. Detailed instructions will be written in individual feature files as development progresses.

Design references: [Project Overview](../PROJECT_OVERVIEW.md), [Network Design](../NETWORK_DESIGN.md), [Application Design](../APPLICATION_DESIGN.md), [Chaincode Design](../CHAINCODE_DESIGN.md).

## 2. Development Approach

- Stage → Feature → Phase → Steps → Verification → Git commit.
- Each phase has one measurable objective. Complete and verify it before moving on.
- After the foundation, build each feature end-to-end across the relevant database, Go engine, NestJS API and Next.js UI. Not every feature needs every layer.
- Use DDD and CQRS in the modular NestJS backend with one PostgreSQL database.
- Create folders and implementation documents only when needed. Follow the agreed structure in Application Design, including centralized `wiki/` documentation.
- Include validation, permissions, error handling, basic logging, audit records and tests as each relevant feature is built. Never commit secrets or generated private network artifacts.

## 3. Ordered Feature Roadmap

All items start unchecked. Mark an item complete only after its feature completion checklist passes. Dependencies below are key prerequisites; follow the listed order for the initial implementation.

### Stage 01 — Project Foundation

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 01 | Project Initialization | Initialize Git and the agreed folder structure | — |
| [ ] | 02 | Backend Setup | Initialize NestJS with DDD and CQRS | 01 |
| [ ] | 03 | Database Setup | Connect PostgreSQL and configure migrations | 02 |
| [ ] | 04 | Blockchain Engine Setup | Initialize Go and its internal REST API | 01 |
| [ ] | 05 | Docker Integration | Learn and implement Docker SDK operations | 04 |
| [ ] | 06 | Frontend Setup | Initialize Next.js and connect to NestJS | 02 |
| [ ] | 07 | Background Job Management | Persist and execute asynchronous jobs | 03, 04 |

**Milestone M1:** Core services run and communicate.

### Stage 02 — Authentication and Authorization

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 08 | User Management | Manage application accounts | 03, 06 |
| [ ] | 09 | Authentication | Implement login, logout and sessions | 08 |
| [ ] | 10 | Authorization | Enforce roles and resource permissions | 09 |

**Milestone M2:** Users can securely access authorized features.

### Stage 03 — Blockchain Infrastructure Management

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 11 | Network Management | Create isolated network environments | 05, 07, 10 |
| [ ] | 12 | Certificate Authority Management | Provision Fabric CAs | 11 |
| [ ] | 13 | Identity Management | Register and enroll identities | 12 |
| [ ] | 14 | Organization Management | Generate MSPs and manage organizations | 13 |
| [ ] | 15 | Organization Membership | Associate application users with organizations | 08, 14 |
| [ ] | 16 | Orderer Management | Provision Raft orderers | 14, 15 |
| [ ] | 17 | Peer Management | Provision peers | 14, 15 |

**Milestone M3:** Provision blockchain infrastructure through the console.

### Stage 04 — Channel Management

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 18 | Channel Creation | Create channels using Channel Participation API | 16, 17 |
| [ ] | 19 | Channel Peer Management | Join peers and verify synchronization | 18 |
| [ ] | 20 | Governance Management | Manage proposals and collect actual admin signatures | 15, 18 |
| [ ] | 21 | Channel Organization Management | Add organizations through approved configuration updates | 19, 20 |
| [ ] | 22 | Channel Configuration Management | Update channel policies and configuration | 20, 21 |

**Milestone M4:** Create a working channel and demonstrate dynamic membership.

### Stage 05 — Chaincode Management

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 23 | Chaincode Packaging | Package a simple Go test chaincode | 19 |
| [ ] | 24 | Chaincode Installation | Install chaincode on peers | 23 |
| [ ] | 25 | Chaincode Approval | Approve chaincode definitions | 24 |
| [ ] | 26 | Chaincode Commitment | Commit definitions under channel policies | 25 |
| [ ] | 27 | Transaction Management | Submit and evaluate transactions; verify valid commits | 26 |

**Milestone M5:** Deploy a test chaincode and execute a transaction.

### Stage 06 — Supplier Onboarding and Verification

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 28 | SupplierTrust Chaincode | Implement supplier, credential and qualification contracts | 27 |
| [ ] | 29 | Enterprise Management | Manage buying enterprise profiles | 15, 28 |
| [ ] | 30 | Supplier Management | Register and manage suppliers | 28, 29 |
| [ ] | 31 | Document Management | Select storage, upload documents and calculate hashes | 30 |
| [ ] | 32 | Supplier Onboarding | Manage invitations and onboarding requests | 29, 30, 31 |
| [ ] | 33 | Credential Verification | Record authorized verification decisions | 28, 32 |
| [ ] | 34 | Supplier Qualification | Record enterprise-specific approval decisions | 33 |
| [ ] | 35 | Credential Lifecycle | Handle expiry, updates and revocation | 33, 34 |
| [ ] | 36 | Verification Sharing | Reuse authorized verification records across enterprises | 21, 35 |

**Milestone M6:** Demonstrate supplier onboarding, verification and reuse.

### Stage 07 — Platform Operations

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 37 | Network Monitoring | Provide node health and operational views | 17, 36 |
| [ ] | 38 | Blockchain Explorer | Inspect authorized blocks and transactions | 27, 36 |
| [ ] | 39 | Notification Management | Notify users of relevant events | 35 |
| [ ] | 40 | Audit Management | Provide searchable administrative and business audit history | 36 |
| [ ] | 41 | Backup and Recovery | Test backup and restoration of persistent data | 36 |

**Milestone M7:** Monitor, audit and recover the platform.

### Stage 08 — Deployment

| Done | ID | Feature | Objective | Dependencies |
| --- | --- | --- | --- | --- |
| [ ] | 42 | System Integration Testing | Verify complete workflows and failure scenarios | 36–41 |
| [ ] | 43 | Deployment | Deploy the tested application | 42 |
| [ ] | 44 | Project Documentation | Complete README, setup guide and demonstration | 43 |

**Milestone M8:** Deliver a tested, demonstrable portfolio project.

## 4. Important Implementation Boundaries

- Start on one Linux development host. Use Docker Compose for static services and the Go Docker SDK for dynamic blockchain resources.
- Use Fabric 2.5.x, Fabric CA, LevelDB, three Raft orderers and the Channel Participation API. Begin with Manufacturing Company and Supplier Verification Agency on `supplier-registry`; add Retail Company later. Network Operator manages the ordering service.
- Before the full governance feature, initial channel creation and peer joining must already enforce the relevant administrator permissions. During organization onboarding, configure anchor peers and verify membership and ledger synchronization.
- Create a minimal organization ownership reference when provisioning CAs and identities; complete the MSP and organization management workflow in Feature 14. Establish a restricted bootstrap administrator before exposing administrative APIs.
- Deploy a small test chaincode before the SupplierTrust chaincode. Use the existing lifecycle features to deploy the business chaincode and ensure newly admitted organizations can endorse as required.
- Document storage: **Not Decided Yet**. Finalize it during Feature 31.
- Fabric is authoritative for committed verification and qualification decisions. Confirm valid commits before updating application read views; support reconciliation on failure.
- Keep confidential documents off-chain. Enforce authorization and private data rules from the chaincode design, including appropriate endorsement for private writes.

## 5. Feature Document Format

Store each guide in `wiki/implementation/`, using its numbered feature name (for example, `01_PROJECT_INITIALIZATION.md`).

```markdown
# Feature XX — Feature Name

## Objective
What this feature achieves.

## Dependencies
Required completed features.

## Expected Outcome
What should work when the feature is complete.

## Implementation Phases

### Phase 01 — Single Objective
Purpose: Why this phase is needed.

- [ ] Step 1
- [ ] Step 2

Verification: How to confirm the expected result.
Git commit: Suggested commit message.

## Completion Checklist
- [ ] Feature works as expected.
- [ ] Relevant tests and permission checks pass.
- [ ] Documentation is updated and changes are committed.
```

## 6. Progress Tracking

- Total stages: 8
- Total implementation items: 44
- Completed items: 0 / 44 (initial baseline)

Use the roadmap checkboxes as the master progress tracker and the phase checklists in each feature guide for detailed progress. Update this plan if implementation reveals a dependency or design change.
