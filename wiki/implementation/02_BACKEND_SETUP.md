# Feature 02 — Backend Setup

## 1. Objective

Initialize the NestJS backend as a modular monolith and establish a simple foundation for Domain-Driven Design (DDD) and Command Query Responsibility Segregation (CQRS).

## 2. Dependencies

- Feature 01 — Project Initialization completed.
- Linux development machine with Git installed.
- Node.js and Yarn (a supported Node.js LTS release compatible with NestJS 11).

## 3. Expected Outcome

A working TypeScript NestJS application inside `backend/`, with domain-oriented modules, CQRS configured, a health endpoint and passing tests. The backend remains part of the existing Git monorepo.

Yarn is the agreed package manager. NestJS 11 remains a proposed version; confirm it before scaffolding. Yarn Classic (1.22.x) is proposed for simplicity; confirm the Yarn major version before proceeding. Commit `yarn.lock` to preserve resolved dependency versions.

## 4. Implementation Phases

Complete one phase at a time. Verify its result and confirm completion before proceeding. Run commands from the repository root unless stated otherwise. Do not initialize a separate Git repository.

### Phase 01 — Verify the Development Environment

Purpose: Ensure the required backend development tools are available.

Run:

```bash
node --version
yarn --version
git status
```

Use a supported Node.js LTS release compatible with NestJS 11 (for example, Node.js 24 LTS). If Node.js or Yarn is missing, install a compatible release before continuing. Record the actual versions used. Confirm the existing repository is on `main` and that there are no unexpected changes.

**Verification:** Node.js and Yarn report compatible versions and Git recognizes the existing repository.

**Git commit:** Not required; no project files are changed.

### Phase 02 — Initialize the NestJS Application

Purpose: Create a working NestJS application inside the existing `backend/` directory.

Confirm `backend/` contains only the initialization placeholder before scaffolding. From the repository root:

```bash
yarn global add @nestjs/cli@11
export PATH="$(yarn global bin):$PATH"
cd backend
nest new . --package-manager yarn --skip-git --strict
```

The `.` initializes NestJS in the existing `backend/` directory. The `export` command makes Yarn's global binaries available in the current terminal. To make that PATH change permanent, add the same `export` line to `~/.bashrc` for Bash or `~/.zshrc` for Zsh. The commands in this guide assume Yarn Classic; if you use modern Yarn, confirm its version before running them.

The CLI generates the TypeScript application, installs dependencies and creates `yarn.lock`. The `--skip-git` option prevents creation of a nested Git repository.

After scaffolding succeeds:

```bash
rm -f .gitkeep
yarn run start:dev
```

In another terminal:

```bash
curl -i http://localhost:3000/
```

**Verification:** The default endpoint returns HTTP 200 and `Hello World!`. Stop the server with Ctrl+C. Confirm `backend/.git` does not exist and the root Git repository detects the generated source files. Review the generated backend `.gitignore` if present; retain the root ignore rules. Record the resolved NestJS versions using `yarn list --pattern "@nestjs/core|@nestjs/common"`.

**Git commit:** From the repository root:

```bash
git add backend/
git diff --cached --stat
git commit -m "chore: initialize NestJS backend"
```

### Phase 03 — Establish the Backend Module Structure

Purpose: Replace the starter example with a minimal modular structure consistent with the agreed DDD architecture.

From the repository root:

```bash
mkdir -p backend/src/modules/health/presentation
```

Create `backend/src/modules/health/presentation/health.controller.ts`:

```typescript
import { Controller, Get } from '@nestjs/common';

@Controller('health')
export class HealthController {
  @Get()
  check() {
    return { status: 'ok' };
  }
}
```

Create `backend/src/modules/health/health.module.ts`:

```typescript
import { Module } from '@nestjs/common';
import { HealthController } from './presentation/health.controller';

@Module({
  controllers: [HealthController],
})
export class HealthModule {}
```

Replace `backend/src/app.module.ts` with:

```typescript
import { Module } from '@nestjs/common';
import { HealthModule } from './modules/health/health.module';

@Module({
  imports: [HealthModule],
})
export class AppModule {}
```

Remove the generated example controller, service and their unit test:

```bash
rm backend/src/app.controller.ts backend/src/app.service.ts backend/src/app.controller.spec.ts
```

Replace `backend/test/app.e2e-spec.ts` with:

```typescript
import { INestApplication } from '@nestjs/common';
import { Test } from '@nestjs/testing';
import request from 'supertest';
import { App } from 'supertest/types';
import { AppModule } from '../src/app.module';

describe('Health (e2e)', () => {
  let app: INestApplication<App>;

  beforeEach(async () => {
    const moduleRef = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();

    app = moduleRef.createNestApplication();
    await app.init();
  });

  afterEach(async () => {
    await app.close();
  });

  it('GET /health returns ok', async () => {
    await request(app.getHttpServer())
      .get('/health')
      .expect(200)
      .expect({ status: 'ok' });
  });
});
```

The health module is a technical module, not a business domain. Do not create empty domain entities, repositories or infrastructure layers. Future business modules will introduce these layers as needed:

```text
modules/<business-module>/
├── domain/
├── application/
│   ├── commands/
│   └── queries/
├── infrastructure/
└── presentation/
```

**Verification:** From `backend/`, run `yarn run build` and `yarn run test:e2e`. Both must succeed.

**Git commit:** From the repository root:

```bash
git add backend/
git commit -m "refactor: establish backend module structure"
```

### Phase 04 — Configure CQRS

Purpose: Configure the agreed CQRS library and verify query dispatch through a simple read-only use case.

From `backend/`:

```bash
yarn add --exact @nestjs/cqrs@11
mkdir -p src/modules/health/application/queries
```

Create `src/modules/health/application/queries/get-health.query.ts`:

```typescript
export class GetHealthQuery {}
```

Create `src/modules/health/application/queries/get-health.handler.ts`:

```typescript
import { IQueryHandler, QueryHandler } from '@nestjs/cqrs';
import { GetHealthQuery } from './get-health.query';

@QueryHandler(GetHealthQuery)
export class GetHealthHandler implements IQueryHandler<GetHealthQuery> {
  execute(): Promise<{ status: string }> {
    return Promise.resolve({ status: 'ok' });
  }
}
```

Update `src/app.module.ts`:

```typescript
import { Module } from '@nestjs/common';
import { CqrsModule } from '@nestjs/cqrs';
import { HealthModule } from './modules/health/health.module';

@Module({
  imports: [CqrsModule.forRoot(), HealthModule],
})
export class AppModule {}
```

Update `src/modules/health/health.module.ts`:

```typescript
import { Module } from '@nestjs/common';
import { GetHealthHandler } from './application/queries/get-health.handler';
import { HealthController } from './presentation/health.controller';

@Module({
  controllers: [HealthController],
  providers: [GetHealthHandler],
})
export class HealthModule {}
```

Update `src/modules/health/presentation/health.controller.ts`:

```typescript
import { Controller, Get } from '@nestjs/common';
import { QueryBus } from '@nestjs/cqrs';
import { GetHealthQuery } from '../application/queries/get-health.query';

@Controller('health')
export class HealthController {
  constructor(private readonly queryBus: QueryBus) {}

  @Get()
  check(): Promise<{ status: string }> {
    return this.queryBus.execute<GetHealthQuery, { status: string }>(
      new GetHealthQuery(),
    );
  }
}
```

Request flow:

```text
GET /health → HealthController → QueryBus → GetHealthHandler → Response
```

Queries retrieve data; commands change state. The health endpoint is used as a small learning example for CQRS, not a requirement that every technical endpoint use CQRS. Command handlers will be introduced when implementing actual write operations. Do not create dummy commands, event sourcing or separate read/write databases.

**Verification:** Run `yarn run build` and `yarn run test:e2e`. The existing health endpoint test must still pass, now through the query handler.

**Git commit:** From the repository root:

```bash
git add backend/
git commit -m "feat: configure backend CQRS"
```

### Phase 05 — Verify the Backend Foundation

Purpose: Establish a passing baseline for future backend development.

Create `backend/src/modules/health/application/queries/get-health.handler.spec.ts`:

```typescript
import { GetHealthHandler } from './get-health.handler';

describe('GetHealthHandler', () => {
  it('returns the application health status', async () => {
    const handler = new GetHealthHandler();
    await expect(handler.execute()).resolves.toEqual({ status: 'ok' });
  });
});
```

From `backend/`, format and verify:

```bash
yarn run format
yarn run lint
yarn run build
yarn test --runInBand
yarn run test:e2e
yarn run start:dev
```

In another terminal:

```bash
curl -i http://localhost:3000/health
```

Expected response: HTTP 200 with body:

```json
{"status":"ok"}
```

This endpoint confirms that the NestJS application responds. It does not check PostgreSQL, Fabric or the Go engine, which are not initialized yet.

**Verification:** Formatting, linting, build, unit tests and end-to-end tests succeed; the running application returns the expected response. Stop the development server. Review Git status and confirm dependencies, build output and secrets are not tracked.

**Git commit:** From the repository root:

```bash
git add backend/
git commit -m "test: verify backend foundation"
git status
```

## 5. Final Backend Structure

Key files and directories (standard generated NestJS configuration files are retained):

```text
backend/
├── src/
│   ├── modules/
│   │   └── health/
│   │       ├── application/
│   │       │   └── queries/
│   │       │       ├── get-health.query.ts
│   │       │       ├── get-health.handler.ts
│   │       │       └── get-health.handler.spec.ts
│   │       ├── presentation/
│   │       │   └── health.controller.ts
│   │       └── health.module.ts
│   ├── app.module.ts
│   └── main.ts
├── test/
│   ├── app.e2e-spec.ts
│   └── jest-e2e.json
├── package.json
├── yarn.lock
├── nest-cli.json
├── tsconfig.json
└── tsconfig.build.json
```

Create `common/`, `config/`, `database/`, `integrations/` and additional domain modules only when their corresponding features require them.

## 6. Completion Criteria

- NestJS application initialized inside `backend/` without a nested Git repository.
- Compatible Node.js and NestJS versions recorded; `yarn.lock` committed.
- Domain-oriented module structure established without unnecessary empty layers.
- `@nestjs/cqrs` configured and query dispatch verified.
- `GET /health` returns HTTP 200 with the expected response.
- Build, lint, unit tests and end-to-end tests pass.
- No secrets, installed dependencies or build artifacts are tracked.
- Completed phase changes are committed.
- Update `wiki/CHAT_CONTEXT.md` with verified progress and relevant commits, and store this guide at `wiki/implementation/02_BACKEND_SETUP.md`.

## 7. Next Feature

Feature 03 — Database Setup (`03_DATABASE_SETUP.md`).

PostgreSQL connectivity and migrations belong to Feature 03. Go, Docker integration, Next.js, background jobs, authentication and business modules remain deferred to their respective features in the implementation plan.
