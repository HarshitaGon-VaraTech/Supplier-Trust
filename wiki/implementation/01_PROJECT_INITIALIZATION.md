# Feature 01 — Project Initialization

## 1. Objective

Create the SupplierTrust Git repository, establish the initial folder structure and organize the existing project documentation.

## 2. Dependencies

- No previous implementation features are required.
- A Linux development machine with Git installed.
- The five existing Markdown documents and this implementation guide.

## 3. Expected Outcome

A local Git repository containing the initial project structure, centralized documentation, a README and a `.gitignore` file. No application services or blockchain nodes are initialized in this feature.

## 4. Implementation Phases

Run the commands in a Linux terminal. Complete one phase and verify it before moving to the next. If the repository already exists, use it instead of creating another one.

### Phase 01 — Initialize the Git Repository

Purpose: Establish version control for the project.

- [ ] Check that Git is installed.

```bash
git --version
```

- [ ] Create the project directory and initialize Git.

```bash
mkdir -p supplier-trust
cd supplier-trust
git init -b main
```

- [ ] Check your Git author configuration.

```bash
git config user.name
git config user.email
```

If either value is missing, configure it locally using your own name and email:

```bash
git config user.name "Your Name"
git config user.email "your-email@example.com"
```

**Verification:** Run `git status` and confirm that you are on branch `main` in the new repository.

**Git commit:** Not required yet; no files have been created.

### Phase 02 — Configure Git Ignore Rules

Purpose: Prevent secrets, dependencies and generated files from entering version control.

- [ ] Create `.gitignore` in the project root with the following content.

```gitignore
# Environment files
.env
.env.*
!.env.example

# Node.js dependencies and build output
node_modules/
.next/
dist/
coverage/

# Blockchain-generated files and downloaded tools
/blockchain/bin/
/blockchain/network/runtime/
/blockchain/network/tmp/

# Local credentials and keys
*.key
*.pem
*_sk
keystore/

# Logs and operating system files
*.log
.DS_Store
```

- [ ] Verify the ignore rules.

```bash
git check-ignore .env backend/node_modules/example blockchain/network/runtime/example
```

**Verification:** All three example paths are printed. Keep private keys and secrets outside the repository; ignore rules are only an additional safeguard. Never force-add sensitive files.

**Git commit:**

```bash
git add .gitignore
git commit -m "chore: configure git ignore rules"
```

### Phase 03 — Create the Initial Folder Structure

Purpose: Establish clear boundaries between the frontend, backend, blockchain and documentation.

- [ ] From the repository root, create the initial directories.

```bash
mkdir -p frontend backend blockchain wiki/implementation
```

- [ ] Add temporary placeholder files so Git can track the empty service directories.

```bash
touch frontend/.gitkeep backend/.gitkeep blockchain/.gitkeep
```

**Verification:** Run `ls -a` and confirm the four directories exist. Run `git status --short` to check the new files.

**Git commit:**

```bash
git add frontend/.gitkeep backend/.gitkeep blockchain/.gitkeep
git commit -m "chore: create initial project structure"
```

Remove the corresponding `.gitkeep` files when real service files are added. Create deeper folders only when needed.

### Phase 04 — Organize Project Documentation

Purpose: Keep all design and implementation documents in one version-controlled location.

- [ ] Copy the latest versions of the existing design documents into `wiki/`.
- [ ] Copy `IMPLEMENTATION_PLAN.md` and this guide into `wiki/implementation/`.
- [ ] Confirm that the following files are present.

```text
wiki/
├── PROJECT_OVERVIEW.md
├── NETWORK_DESIGN.md
├── APPLICATION_DESIGN.md
├── CHAINCODE_DESIGN.md
└── implementation/
    ├── IMPLEMENTATION_PLAN.md
    └── 01_PROJECT_INITIALIZATION.md
```

Use your file manager or `cp` with the actual location of your downloaded documents. Do not create duplicate documentation directories.

**Verification:** Run `find wiki -type f | sort`. Confirm all six documents exist and that the relative links in the implementation plan point to the correct files.

**Git commit:**

```bash
git add wiki/
git commit -m "docs: add project design and implementation guides"
```

### Phase 05 — Create the Project README

Purpose: Provide a clear entry point for anyone opening the repository.

- [ ] Create `README.md` in the project root with the following initial content.

```markdown
# SupplierTrust

A Blockchain-as-a-Service platform for enterprise supplier onboarding and verification using Hyperledger Fabric.

## Technology Stack

Next.js, NestJS (DDD and CQRS), Go, Hyperledger Fabric 2.5.x, PostgreSQL, Docker and Git.

## Documentation

- [Project Overview](wiki/PROJECT_OVERVIEW.md)
- [Network Design](wiki/NETWORK_DESIGN.md)
- [Application Design](wiki/APPLICATION_DESIGN.md)
- [Chaincode Design](wiki/CHAINCODE_DESIGN.md)
- [Implementation Plan](wiki/implementation/IMPLEMENTATION_PLAN.md)

## Project Status

Under development. Features are implemented incrementally according to the implementation plan.
```

**Verification:** Open `README.md` in a Markdown preview and check that the documentation links work.

**Git commit:**

```bash
git add README.md
git commit -m "docs: add initial project README"
```

## 5. Final Project Structure

```text
supplier-trust/
├── frontend/
│   └── .gitkeep
├── backend/
│   └── .gitkeep
├── blockchain/
│   └── .gitkeep
├── wiki/
│   ├── PROJECT_OVERVIEW.md
│   ├── NETWORK_DESIGN.md
│   ├── APPLICATION_DESIGN.md
│   ├── CHAINCODE_DESIGN.md
│   └── implementation/
│       ├── IMPLEMENTATION_PLAN.md
│       └── 01_PROJECT_INITIALIZATION.md
├── .gitignore
└── README.md
```

Git also creates a hidden `.git/` directory. The remaining target directories and configuration files from Application Design will be introduced in later features.

## 6. Completion Checklist

- [ ] Git repository initialized on `main`.
- [ ] Git ignore rules configured and verified.
- [ ] Initial project directories created.
- [ ] All six documentation files placed in `wiki/`.
- [ ] README created and documentation links verified.
- [ ] No secrets or generated network artifacts are tracked.
- [ ] All completed phase changes are committed.

After completing these checks, mark the phase checkboxes in this guide, mark Feature 01 complete in `IMPLEMENTATION_PLAN.md`, and update its completed count to `1 / 44` and next item to Feature 02.

```bash
git add wiki/implementation/01_PROJECT_INITIALIZATION.md wiki/implementation/IMPLEMENTATION_PLAN.md
git commit -m "docs: mark project initialization complete"
git status
git log --oneline
```

The working tree should be clean and the commit history should show the completed phases.

## 7. Next Feature

Feature 02 — Backend Setup (`02_BACKEND_SETUP.md`).

NestJS initialization, DDD and CQRS configuration, PostgreSQL, Go, Docker and Next.js setup are intentionally deferred to their respective features. A remote Git repository is optional and is not required to complete this feature.
