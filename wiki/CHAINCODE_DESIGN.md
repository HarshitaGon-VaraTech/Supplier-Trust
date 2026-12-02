# SupplierTrust — Chaincode Design

## 1. Overview

Chaincode defines the business rules executed on the Hyperledger Fabric network. It manages supplier registration, credential verification and enterprise-specific supplier qualification.

- Language: Go
- Blockchain: Hyperledger Fabric 2.5.x
- Channel: `supplier-registry`
- State database: LevelDB

## 2. Chaincode Structure

Use one chaincode package, `supplier-trust`, containing three logical contracts. This keeps deployment simple and allows related records to be updated within one transaction.

| Contract | Responsibility |
| --- | --- |
| Supplier | Register suppliers and maintain their ledger references. |
| Credential | Submit, verify, reject and revoke credentials. |
| Qualification | Record each enterprise's supplier approval decisions. |

## 3. Ledger Data Models

These are logical models, not final Go structures.

| Record | Main fields |
| --- | --- |
| Supplier | Supplier ID, sponsoring MSP, owner identity reference, status. |
| Credential | Credential ID, supplier ID, credential type, document hash, status, verifier identity reference, verification time, expiry date. |
| Qualification | Enterprise MSP, supplier ID, decision, decision time, supporting credential IDs. |

Use unique IDs and composite keys for supplier, credential and enterprise-supplier lookups. Store qualification records separately for each enterprise. Ledger history preserves previous committed decisions.

## 4. Contract Functions

### Supplier Contract

| Function | Type | Authorized caller |
| --- | --- | --- |
| RegisterSupplier | Write | Supplier client with an authorized supplier ID. |
| GetSupplier | Read | Authorized participant. |

### Credential Contract

| Function | Type | Authorized caller |
| --- | --- | --- |
| SubmitCredential | Write | Supplier owning the record. |
| VerifyCredential | Write | Authorized verifier. |
| RejectCredential | Write | Authorized verifier. |
| RevokeCredential | Write | Authorized verifier responsible for the credential. |
| GetCredential | Read | Authorized participant. |
| ListSupplierCredentials | Read | Authorized participant. |

### Qualification Contract

| Function | Type | Authorized caller |
| --- | --- | --- |
| ApproveSupplier | Write | Authorized enterprise user. |
| RejectSupplier | Write | Authorized enterprise user. |
| SuspendSupplier | Write | Authorized enterprise user. |
| GetQualification | Read | Authorized enterprise user or other permitted participant. |

Function names are proposed and can be refined during implementation.

## 5. Business Workflow and Rules

```mermaid
flowchart TD
    S[Supplier registers] --> D[Supplier submits credential hash]
    D --> V[Verifier reviews document]
    V -->|Valid| A[Credential verified]
    V -->|Invalid| R[Credential rejected]
    A --> E[Enterprise reviews credentials]
    E -->|Accept| Q[Supplier approved]
    E -->|Decline| X[Supplier rejected]
```

- Suppliers can submit credentials only for their own registered supplier record.
- Only authorized verifiers can verify, reject or revoke credentials.
- Credential status: `SUBMITTED`, `VERIFIED`, `REJECTED`, `REVOKED`.
- Expiry is determined from the recorded expiry date; it does not require an automatic blockchain transaction.
- Updated documents receive new credential IDs and hashes. Existing verification evidence must not be overwritten.
- Enterprises approve suppliers independently using their own qualification requirements and valid credentials.
- Qualification status: `APPROVED`, `REJECTED`, `SUSPENDED`. No decision means pending review.
- Expired or revoked credentials trigger application review of affected approvals. An authorized enterprise can suspend its approval.
- Reject duplicate IDs and invalid state transitions. Use deterministic transaction timestamps for time-based write validation, not the peer's local clock.

## 6. Access Control and Privacy

Chaincode checks the caller's Fabric MSP, trusted role attributes and ownership where applicable. Do not trust a role or enterprise ID supplied only as a function argument.

| Participant | Permission |
| --- | --- |
| Supplier | Register and submit its own credentials. |
| Buying enterprise | Review authorized evidence and manage its own qualification decisions. |
| Supplier Verification Agency | Record authorized verification and revocation decisions. |
| Network Operator | Manage infrastructure; no automatic business transaction permission. |
| Auditor | Read authorized records through the application. |

Organization names and MSP IDs must not be hardcoded in business logic. Use trusted network-specific role configuration and scoped client identities issued by the relevant organization.

| Storage | Data |
| --- | --- |
| Shared ledger | Non-sensitive supplier references, credential hashes and verification evidence intended for all channel members. |
| Private data collections | Enterprise-specific qualification details and confidential on-chain records. |
| Off-chain | Original documents, full supplier profiles, sensitive identifiers and supporting information. |

For the MVP, use each enterprise's implicit organization collection for confidential qualification records. Other enterprises do not receive the private values. Use collection-authorized peers for private reads and pass confidential write inputs through Fabric transient data, not ordinary transaction arguments. Private data hashes remain visible on the channel; avoid sensitive or predictable values without suitable protection.

Shared ledger data is visible to channel members, including later members joining from genesis. Chaincode query permissions alone cannot hide it. Document sharing permissions are enforced by the application. Document storage technology: Not Decided Yet.

## 7. Endorsement Policies

Use the channel's majority endorsement policy initially, as defined in `NETWORK_DESIGN.md`.

- Before Retail Company joins: two of two application organizations.
- After Retail Company joins: two of three application organizations.

For enterprise-private qualification writes, use the owning organization's implicit collection endorsement policy. Keep these transactions separate from shared credential updates. Confirm the effective policies during implementation.

Endorsement and caller authorization are separate checks. A valid endorsement does not give a supplier permission to verify its own documents.

## 8. Application Integration

```mermaid
flowchart LR
    UI[Next.js] --> API[NestJS]
    API --> H[CQRS Handlers]
    H --> G[Go Engine]
    G --> GW[Fabric Gateway]
    GW --> CC[SupplierTrust Chaincode]
    H --> DB[(PostgreSQL)]
```

- Commands submit state-changing transactions through the Go engine using the authorized participant identity.
- Queries evaluate chaincode or read the authorized PostgreSQL view.
- Update the application view only after a valid Fabric commit. Track transaction IDs and reconcile failed database updates.
- Fabric is authoritative for committed verification and qualification decisions. PostgreSQL stores application data and synchronized views.
- NestJS manages invitations, document uploads, notifications and workflows. Chaincode enforces on-chain business rules.

## 9. Chaincode Lifecycle

The BaaS console manages the Fabric chaincode lifecycle through the Go engine:

1. Package the chaincode.
2. Install it on required endorsing peers.
3. Approve the definition for participating organizations.
4. Check commit readiness.
5. Commit the definition according to the channel lifecycle policy.
6. Execute a test transaction and confirm its commit status.

When Retail Company joins, install the package and approve the existing definition as needed for endorsement. Future upgrades follow the Fabric lifecycle with an incremented definition sequence.

## 10. Initial Scope

Implement supplier registration, credential submission, manual verification, revocation and independent enterprise qualification. Demonstrate authorized verification reuse after Retail Company joins.

Detailed Go structures, function signatures, role configuration, private data tests and implementation steps will be defined in the feature implementation documents. No payment processing, automated government verification or external API calls from chaincode are required.
