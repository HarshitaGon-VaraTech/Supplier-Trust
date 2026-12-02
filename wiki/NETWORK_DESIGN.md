# SupplierTrust — Network Design

## 1. Overview

SupplierTrust uses a permissioned Hyperledger Fabric network to share supplier credential verification records between buying enterprises and independent verification agencies.

The BaaS platform provisions and manages blockchain components dynamically through a Go engine and Docker. 

## 2. Technology Stack

| Component | Technology |
| --- | --- |
| Blockchain | Hyperledger Fabric 2.5.x |
| Identity management | Hyperledger Fabric CA |
| Consensus | Raft (etcdraft) |
| State database | LevelDB |
| Blockchain management | Go |
| Container management | Docker Engine Go SDK |
| Initial service deployment | Docker Compose |
| Channel management | Channel Participation API |
| Transaction integration | Fabric Gateway Go SDK |

## 3. Participating Organizations

| Organization | MSP ID | Responsibility |
| --- | --- | --- |
| Manufacturing Company | `ManufacturerMSP` | Onboard and approve suppliers. |
| Retail Company | `RetailerMSP` | Reuse verified credentials and independently approve suppliers. |
| Supplier Verification Agency | `VerifierMSP` | Verify and revoke supplier credentials. |
| Network Operator | `OrdererMSP` | Operate the ordering service. |

Suppliers are application users with scoped client identities issued by their sponsoring enterprise. They do not require dedicated peers or CAs. Auditors can initially be authorized read-only application users.

Each organization has its own MSP and administrative signing identity. The consortium operator manages infrastructure but should not automatically control every organization's signing keys.

## 4. Initial Network Topology

| Component | Quantity | Description |
| --- | ---: | --- |
| Application organizations | 3 | Two enterprises and one verifier. |
| Ordering organizations | 1 | Operates the shared ordering service. |
| Peers | 3 | One per application organization. |
| Orderers | 3 | One Raft ordering cluster. |
| Fabric CA servers | 4 | One per organization, including ordering. |
| Application channels | 1 | Shared supplier registry. |

For local development, each CA server may host separate enrollment and TLS CA instances. Each organization therefore has separate enrollment and TLS trust roots without requiring eight containers.

```mermaid
flowchart TD
    subgraph E1[Manufacturing Company]
        CA1[CA] -. issues identities .-> P1[Peer 0]
    end
    subgraph E2[Retail Company]
        CA2[CA] -. issues identities .-> P2[Peer 0]
    end
    subgraph V[Supplier Verification Agency]
        CA3[CA] -. issues identities .-> P3[Peer 0]
    end
    subgraph O[Network Operator]
        CA4[CA] -. issues identities .-> R[3 Raft Orderers]
    end
    P1 --- C[Supplier Registry Channel]
    P2 --- C
    P3 --- C
    R --- C
```

The channel is a logical shared ledger, not a separate container. Each joined peer maintains its own copy of the channel ledger.

Start with Manufacturing Company and Supplier Verification Agency on the channel. Add Retail Company later through the organization onboarding workflow to demonstrate dynamic membership. The table shows the intended topology after onboarding.

## 5. Identity and Membership

Fabric CA issues X.509 certificates. The Membership Service Provider (MSP) defines which certificates and roles are trusted by an organization and channel.

| Identity | Purpose |
| --- | --- |
| CA registrar | Registers and enrolls authorized identities. |
| Organization admin | Signs authorized administrative operations. |
| Peer identity | Identifies a peer within its organization. |
| Orderer identity | Identifies an ordering node. |
| Enterprise client | Submits enterprise business transactions. |
| Verifier client | Submits credential verification decisions. |
| Supplier client | Submits its own registration and credential records. |

Use Node OUs to distinguish admin, peer, orderer and client identities. Business roles are enforced separately through chaincode and application authorization.

Public MSP definitions contain trust certificates and configuration, not private signing keys. Protect private keys separately and use TLS for node communication. The orderer administration endpoint requires mutual TLS.

## 6. Peers and Ordering Service

### Peers

- Maintain the ledger and world state for joined channels.
- Execute and endorse chaincode transactions.
- Validate and commit blocks received from the ordering service.
- Use persistent Docker volumes for ledger data and protected identity material.

Configure gossip and an anchor peer for each application organization as part of channel configuration. A peer may join multiple authorized channels.

### Ordering service

Three orderers use Raft to agree on transaction ordering and distribute blocks. A majority of two is required for progress. Raft tolerates one crash failure, not malicious consensus participants.

All three orderers participate in the initial channel. Running them on one development machine does not provide host-level fault tolerance. A production deployment should distribute them across independent failure domains and add peer redundancy where required.

## 7. Channel Design

| Property | Initial configuration |
| --- | --- |
| Channel ID | `supplier-registry` |
| Initial application members | Manufacturing Company and Supplier Verification Agency |
| Later member | Retail Company |
| Ordering service | Three Raft orderers |
| Purpose | Supplier registration, credential verification and qualification records. |

Use the Channel Participation API without a legacy system channel. Fabric 2.5.x supports this approach. Configure orderers with `General.BootstrapMethod: none` and `ChannelParticipation.Enabled: true`.

The BaaS console must support creating additional channels and managing their memberships. Do not create a separate channel for every supplier.

### Data privacy

- Shared ledger: non-sensitive supplier references and verification evidence intended for all channel members.
- Private data collections: confidential business records shared only with authorized member organizations, where needed.
- Off-chain storage: original documents, personal information and sensitive identifiers.

All channel members can access ordinary channel ledger data, including historical blocks when joining from genesis. Application access controls alone do not hide that data from peer operators. Keep confidential data out of the shared ledger from the beginning. Private collection membership and access rules will be finalized in `CHAINCODE_DESIGN.md`.

## 8. Governance and Transaction Policies

| Operation | Initial policy |
| --- | --- |
| Add an application organization | Majority of existing application organization admins. |
| Change application channel policies | Required signatures under the current modification policy. |
| Change ordering configuration | Applicable ordering or channel administration policy. |
| Join a peer | Authorized administrator of the admitted organization. |
| Approve chaincode definition | Each participating organization's authorized admin. |
| Commit chaincode definition | Channel lifecycle endorsement policy (majority by default). |
| Endorse business transactions | Channel endorsement policy (majority by default). |

With two initial application organizations, majority requires both. With three, majority requires two. Actual configuration policies must be verified during implementation.

Endorsement is not the same as business authorization. Chaincode must separately enforce that only authorized verifiers can verify credentials, suppliers can submit their own records, and enterprises can make their own qualification decisions. Additional endorsement requirements can be introduced for sensitive operations.

## 9. BaaS Management Architecture

```mermaid
flowchart TD
    UI[Next.js BaaS Console] --> API[NestJS Management API]
    API --> DB[(PostgreSQL)]
    API --> GO[Go Blockchain Engine]
    GO --> D[Docker Engine SDK]
    GO --> A[Fabric Admin Tools and CA APIs]
    GO --> G[Fabric Gateway]
    D --> F[Fabric Containers]
    A --> F
    G --> F
```

| Component | Responsibility |
| --- | --- |
| NestJS | Validate requests, manage permissions, track jobs and approvals. |
| Go engine | Execute authorized provisioning, Fabric administration and transaction operations. |
| Docker SDK | Create containers, networks and persistent volumes. |
| Fabric administrative tools | Generate channel configuration, join nodes and update membership. |
| Fabric Gateway | Submit and evaluate business transactions using authorized identities. |
| PostgreSQL | Store resource metadata, operation status and audit information. |

Fabric channel configuration is authoritative for blockchain membership. PostgreSQL maintains an operational view, not a replacement for Fabric state.

## 10. Network Provisioning Workflow

1. Create a network environment and Docker network.
2. Provision organization CAs and enroll administrative identities.
3. Generate public MSP definitions.
4. Provision the three ordering nodes with TLS and persistent storage.
5. Provision initial enterprise and verifier peers.
6. Generate the application channel genesis block using `configtxgen`.
7. Join orderers using `osnadmin channel join` and verify Raft readiness.
8. Join initial peers using `peer channel join` and configure anchor peers.
9. Package, install, approve and commit the supplier chaincode.
10. Verify ledger synchronization and execute a test transaction.

### Adding a new organization

1. Provision the new organization's CA, identities, MSP and peer.
2. Fetch the current channel configuration.
3. Prepare the membership configuration update and collect required admin signatures.
4. Submit the update and confirm it has committed.
5. Join the new peer to the channel and verify ledger synchronization.
6. Install chaincode and approve the existing definition as needed for endorsement.
7. Verify authorized access to shared supplier records.

Use background jobs for long-running operations. Check existing resource state before retrying, and serialize configuration updates per channel.

## 11. Application Integration

```mermaid
flowchart LR
    U[Supplier / Enterprise / Verifier] --> N[Next.js]
    N --> B[NestJS]
    B --> G[Go Engine]
    G --> P[Fabric Gateway on Peer]
    P --> C[Supplier Chaincode]
    B --> S[(Private Document Storage)]
```

The application stores original documents off-chain and submits authorized hashes and verification records to Fabric. The Go engine uses the appropriate participant identity to sign transactions. Confirm successful commit status before reporting a blockchain write as completed.

## 12. Deployment and Security

Start with a single Linux development host. Use Docker Compose for static application services and the Docker SDK for dynamically managed blockchain resources.

- Isolate network resources by network ID and use unique container names and endpoints.
- Keep Fabric administrative endpoints and Docker access private.
- Restrict Docker daemon access to the Go provisioning component; it is highly privileged.
- Protect private keys and enrollment secrets; never commit them to Git.
- Use persistent volumes and encrypted, access-controlled backups.
- Monitor node health, certificate expiry and provisioning failures.
- Preserve administrative audit records and test recovery before production use.

## 13. Initial Scope and Future Expansion

The MVP demonstrates one working procurement consortium, dynamic organization onboarding, channel creation, peer joining, chaincode deployment and supplier verification transactions.

The engine should support additional isolated network environments without hardcoding organization names or channel IDs. Multi-host automation, additional peers, monitoring, automated certificate rotation and high availability can be developed later.

