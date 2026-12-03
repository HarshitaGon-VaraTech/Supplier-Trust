# Feature 03 — Database Setup

## 1. Objective

Connect the NestJS backend to PostgreSQL using TypeORM and establish a repeatable database migration workflow.

## 2. Dependencies

- Feature 02 — Backend Setup completed.
- Existing Linux development host, Node.js, Yarn and NestJS backend.
- An installed and running PostgreSQL server, with a database and credentials available.

## 3. Expected Outcome

NestJS connects to one PostgreSQL database for both commands and queries. Database configuration is shared by NestJS and the TypeORM migration CLI. Schema changes are managed through migrations, not automatic synchronization. Automatic migration execution is controlled by `POSTGRES_MIGRATIONS_RUN`; it defaults to `false` in the existing configuration. Existing CQRS health endpoint, Swagger documentation and tests continue to work.

TypeORM is the agreed ORM. Use the existing Yarn version and lockfile. The examples assume NestJS 11, TypeORM 0.3.x and the CommonJS-compatible NestJS starter from Feature 02. Confirm actual installed versions before proceeding. PostgreSQL 17 is a proposed development baseline; a supported compatible PostgreSQL version already installed locally is acceptable. Use a native local PostgreSQL installation for this feature; Docker integration remains deferred. No business tables are introduced.

## 4. Implementation Phases

Complete one phase at a time. Verify and confirm its result before moving forward. Paths are relative to the repository root unless otherwise stated. Do not create another Git repository.

### Phase 01 — Configure Database Environment Variables

Purpose: Keep database credentials outside source code and version control.

The repository-root `.env.example` already documents the application and database settings:

```dotenv
# Application
NODE_ENV=development
PORT=3000

# PostgreSQL - replace the password before use
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=supplier-trust-db
POSTGRES_USER=Supplier-Trust
POSTGRES_PASSWORD=replace-with-your-password
POSTGRES_SYNCHRONIZE=false
POSTGRES_MIGRATIONS_RUN=false
```

From the repository root, if `.env` does not already exist:

```bash
cp .env.example .env
chmod 600 .env
```

Edit `.env` and replace the example values with the actual database credentials, including the password. Preserve any existing environment settings. Quote values containing spaces or `#` as needed for dotenv parsing. The password shown in `.env.example` is a placeholder; never put actual credentials there.

**Verification:** From the repository root:

```bash
git check-ignore .env
git status --short --untracked-files=all
```

The first command prints `.env`. The example file must be trackable, and the real `.env` must not be tracked. Check `git ls-files .env` (no output expected).

**Git commit:**

```bash
git add .env.example
git commit -m "chore: document database environment variables"
```

### Phase 02 — Install TypeORM and Required Dependencies

Purpose: Install the database integration libraries without introducing business modules.

These dependencies are already listed in `backend/package.json`. Check the installed versions and lockfile; install any missing dependencies from `backend/` using the existing Yarn workflow.

- `@nestjs/typeorm`: NestJS integration and dependency injection.
- `typeorm`: ORM and migration tooling.
- `pg`: PostgreSQL driver.
- `dotenv`: Load the same local environment file in both NestJS and the standalone migration CLI.

Use `dotenv` directly to keep this initial shared configuration small. Do not add a second configuration framework just for this feature. If the existing backend already has a configuration mechanism, discuss how to reuse it before replacing anything.

**Verification:**

```bash
yarn list --pattern '@nestjs/typeorm|typeorm|pg|dotenv'
yarn run build
```

Confirm compatible resolved versions and review any peer dependency warnings. Do not ignore incompatible dependencies. Commit the resolved lockfile.

**Git commit:** From the repository root:

```bash
git add backend/package.json backend/yarn.lock
git commit -m "chore: install TypeORM and PostgreSQL dependencies"
```

### Phase 03 — Establish the Database Module and Connection

Purpose: Connect NestJS to PostgreSQL through shared infrastructure configuration.

From `backend/`:

```bash
mkdir -p src/configurations/database src/migrations/dba src/migrations/seeds
```

The existing `src/configurations/environment.config.ts` loads the repository-root `.env` regardless of the working directory, preserves explicitly supplied process variables, and parses the application and database settings. `main.ts` calls `loadEnvironmentConfiguration()` directly before creating the NestJS application. The configuration validates ports and booleans, but database credentials are optional until the database connection is configured. Its current contents are:

```typescript
import { resolve } from 'node:path';
import { config } from 'dotenv';

export interface EnvironmentConfiguration {
  application: { port: number; nodeEnv: string };
  database: {
    host: string;
    port: number;
    username: string | undefined;
    password: string | undefined;
    name: string | undefined;
    synchronize: boolean;
    migrationsRun: boolean;
  };
}

function port(
  value: string | undefined,
  name: string,
  fallback: number,
): number {
  if (value === undefined) return fallback;
  if (!/^\d+$/.test(value) || Number(value) < 1 || Number(value) > 65535) {
    throw new Error(`${name} must be a valid port number (1-65535)`);
  }
  return Number(value);
}

function boolean(value: string | undefined, name: string): boolean {
  if (value === undefined) return false;
  if (value !== 'true' && value !== 'false') {
    throw new Error(`${name} must be true or false`);
  }
  return value === 'true';
}

/** Parse settings independently of file loading, so other entry points can reuse them. */
export function parseEnvironment(
  env: NodeJS.ProcessEnv,
): EnvironmentConfiguration {
  return {
    application: {
      port: port(env.PORT, 'PORT', 3000),
      nodeEnv: env.NODE_ENV ?? 'development',
    },
    database: {
      host: env.POSTGRES_HOST ?? 'localhost',
      port: port(env.POSTGRES_PORT, 'POSTGRES_PORT', 5432),
      username: env.POSTGRES_USER,
      password: env.POSTGRES_PASSWORD,
      name: env.POSTGRES_DB,
      synchronize: boolean(env.POSTGRES_SYNCHRONIZE, 'POSTGRES_SYNCHRONIZE'),
      migrationsRun: boolean(
        env.POSTGRES_MIGRATIONS_RUN,
        'POSTGRES_MIGRATIONS_RUN',
      ),
    },
  };
}

/** Load the repository-root .env; supplied process variables take precedence. */
export function loadEnvironmentConfiguration(): EnvironmentConfiguration {
  const result = config({ path: resolve(__dirname, '../../../.env') });
  if (
    result.error &&
    (result.error as NodeJS.ErrnoException).code !== 'ENOENT'
  ) {
    throw result.error;
  }
  return parseEnvironment(process.env);
}
```

Create `src/configurations/database/postgres.config.ts` to share the parsed database settings with NestJS and the TypeORM CLI. Require credentials at the point where a database connection is configured:

```typescript
import { join } from 'node:path';
import { DataSourceOptions } from 'typeorm';
import { loadEnvironmentConfiguration } from '../environment.config';

export function databaseOptions(): DataSourceOptions {
  const database = loadEnvironmentConfiguration().database;
  for (const [name, value] of Object.entries({
    POSTGRES_HOST: database.host,
    POSTGRES_USER: database.username,
    POSTGRES_PASSWORD: database.password,
    POSTGRES_DB: database.name,
  })) {
    if (!value?.trim()) {
      throw new Error(`Missing database environment variable: ${name}`);
    }
  }

  return {
    type: 'postgres',
    host: database.host,
    port: database.port,
    username: database.username,
    password: database.password,
    database: database.name,
    entities: [join(__dirname, '../../modules/**/*.orm-entity{.ts,.js}')],
    migrations: [join(__dirname, '../../migrations/dba/*{.ts,.js}')],
    synchronize: database.synchronize,
    migrationsRun: database.migrationsRun,
    logging: false,
  };
}
```

The root `.env` is for local development. Explicit process environment variables take precedence. Remote database TLS and deployment secrets are deferred to deployment.

Create `src/configurations/database/database.module.ts`:

```typescript
import { Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { databaseOptions } from './postgres.config';

@Module({
  imports: [TypeOrmModule.forRootAsync({ useFactory: databaseOptions })],
})
export class DatabaseModule {}
```

In `src/app.module.ts`, import `DatabaseModule` and append it to the existing `imports` array. Preserve the existing CQRS and HealthModule imports and all other configuration.

```typescript
import { DatabaseModule } from './configurations/database/database.module';
```

**Verification:**

```bash
yarn run build
yarn run start:dev
```

The application should initialize without database connection errors. In another terminal:

```bash
curl -i http://localhost:3000/health
```

Expected HTTP 200 and `{"status":"ok"}`. This existing endpoint checks application responsiveness, not database readiness. Stop the server with Ctrl+C. If connection fails, verify PostgreSQL service status, credentials and port using your VS Code PostgreSQL extension. Do not log passwords.

**Git commit:** From the repository root:

```bash
git add backend/src/configurations backend/src/app.module.ts
git commit -m "feat: configure PostgreSQL database connection"
```

### Phase 04 — Configure Database Migrations

Purpose: Establish an explicit and reversible migration workflow using the same database settings as NestJS.

From `backend/`:

```bash
mkdir -p src/migrations/dba src/migrations/seeds
```

Create `src/configurations/database/data-source.ts`:

```typescript
import { DataSource } from 'typeorm';
import { databaseOptions } from './postgres.config';

export default new DataSource(databaseOptions());
```

Add these entries to the existing `scripts` object in `backend/package.json`; do not replace other scripts:

```json
{
  "migration:generate": "typeorm-ts-node-commonjs migration:generate -d src/configurations/database/data-source.ts",
  "migration:show": "typeorm-ts-node-commonjs migration:show -d src/configurations/database/data-source.ts",
  "migration:run": "typeorm-ts-node-commonjs migration:run -d src/configurations/database/data-source.ts",
  "migration:revert": "typeorm-ts-node-commonjs migration:revert -d src/configurations/database/data-source.ts"
}
```

The `dba` directory contains schema migrations; `seeds` is reserved for seed data and is excluded from the TypeORM migration glob. Define a separate seed workflow when needed. Do not add `_base.ts` until it has a concrete purpose.

The NestJS starter includes `ts-node`; verify it is installed. If missing, install a compatible version using Yarn. These scripts assume the CommonJS-compatible starter; if your project uses native ESM, discuss the CLI adjustment before proceeding.

Create a temporary migration to verify the complete lifecycle without adding a business table:

```bash
yarn run typeorm-ts-node-commonjs migration:create src/migrations/dba/VerifyMigrationSetup
```

In the generated timestamped file, retain its generated class name and replace the bodies of `up` and `down` with the following (keep the generated imports and method signatures):

```typescript
public async up(queryRunner: QueryRunner): Promise<void> {
  await queryRunner.query('CREATE TABLE migration_setup_check (id integer PRIMARY KEY)');
}

public async down(queryRunner: QueryRunner): Promise<void> {
  await queryRunner.query('DROP TABLE migration_setup_check');
}
```

This is a temporary local verification migration, not a permanent application schema change. Use only the dedicated development database. Do not run this exercise against an existing shared or production database.

**Verification:**

```bash
yarn run migration:show
yarn run migration:run
yarn run migration:show
```

The migration changes from pending to executed. In your VS Code PostgreSQL extension, connected to the configured database, run:

```sql
SELECT to_regclass('public.migration_setup_check');
```

Expected: `migration_setup_check`. Then run in the terminal:

```bash
yarn run migration:revert
yarn run migration:show
```

Confirm the migration is pending again and the same SQL check returns NULL. Only after successful rollback, delete the exact temporary migration file you created (not the entire migrations directory). Add a `.gitkeep` to each empty migration directory. TypeORM's own migrations bookkeeping table may remain; this is expected.

```bash
touch src/migrations/dba/.gitkeep src/migrations/seeds/.gitkeep
yarn run migration:show
yarn run build
```

No application migrations should remain pending or executed. Future features generate real migrations using, for example, `yarn run migration:generate src/migrations/dba/CreateUsers`. Review generated SQL before running it. Commit real migrations and never delete or rewrite migrations already applied to shared environments. Keep `POSTGRES_SYNCHRONIZE=false`. Set `POSTGRES_MIGRATIONS_RUN=true` in the local `.env` if automatic application of pending migrations on startup is desired; the supplied default is `false`. Production migration execution will be defined during deployment.

**Git commit:** From the repository root:

```bash
git add backend/src/configurations/database/data-source.ts backend/src/migrations backend/package.json backend/yarn.lock
git commit -m "feat: configure TypeORM migration workflow"
```

### Phase 05 — Verify Database Integration

Purpose: Confirm the backend and database work together without regressing Feature 02.

Add a database integration test at `backend/test/database.e2e-spec.ts`:

```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { DataSource } from 'typeorm';
import { AppModule } from '../src/app.module';

describe('Database integration', () => {
  let moduleRef: TestingModule;

  beforeAll(async () => {
    moduleRef = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();
  });

  afterAll(async () => {
    await moduleRef?.close();
  });

  it('connects to PostgreSQL and executes a read-only query', async () => {
    const dataSource = moduleRef.get(DataSource);
    expect(dataSource.isInitialized).toBe(true);
    const result: unknown = await dataSource.query('SELECT 1 AS value');
    expect(result).toEqual([{ value: 1 }]);
  });
});
```

This test uses the configured local development database and does not write data. Existing application end-to-end tests now require PostgreSQL to be running because AppModule initializes the database connection. Introduce an isolated test database before adding tests that modify business data.

From `backend/`:

```bash
yarn run format
yarn run lint
yarn run build
yarn test --runInBand
yarn run test:e2e --runInBand
yarn run migration:show
yarn run start:dev
```

In another terminal:

```bash
curl -i http://localhost:3000/health
curl -i http://localhost:3000/api/docs-json
```

Open `http://localhost:3000/api/docs` and execute `GET /health`. Confirm the existing endpoint and OpenAPI documentation still work. No new REST endpoint is needed for this feature; do not expose database credentials, connection details or raw errors through Swagger. Future REST endpoints must be documented in their presentation layer.

**Verification:** Build, lint, unit and end-to-end tests pass, including the database query test. The migration CLI connects successfully, the temporary verification table is absent, and Swagger remains functional. Stop the server. Review Git status and ensure `.env`, dependencies and generated files are not tracked.

**Git commit:** From the repository root:

```bash
git add backend/test/database.e2e-spec.ts
git status --short
```

Review and stage any intentional formatting changes individually, then:

```bash
git commit -m "test: verify PostgreSQL integration"
git status
```

## 5. Final Backend Structure

Key additions to the existing Feature 02 structure:

```text
backend/
├── src/
│   ├── configurations/
│   │   ├── database/
│   │   │   ├── postgres.config.ts
│   │   │   ├── data-source.ts
│   │   │   └── database.module.ts
│   │   └── environment.config.ts
│   ├── migrations/
│   │   ├── dba/
│   │   │   └── .gitkeep
│   │   └── seeds/
│   │       └── .gitkeep
│   ├── modules/
│   │   └── health/                 # Existing CQRS module
│   ├── app.module.ts
│   └── main.ts                     # Existing Swagger setup
├── test/
│   ├── app.e2e-spec.ts
│   └── database.e2e-spec.ts
├── package.json
└── yarn.lock
```

When a real business module requires persistence, introduce its ORM entities and repository implementations in `infrastructure/`, repository interfaces in `domain/` where useful, and command/query handlers in `application/`. Register module-specific repositories with `TypeOrmModule.forFeature()`. Simple read queries need not instantiate domain entities. Both sides use the same database. No generic repository abstraction, event sourcing, message broker or separate read database is required.

## 6. Completion Criteria

- PostgreSQL runs locally with the configured database and application account.
- Environment template is committed; actual credentials are ignored and untracked.
- Compatible TypeORM dependencies and Yarn lockfile are committed.
- NestJS and migration CLI use shared database configuration.
- Automatic schema synchronization is disabled; migration execution follows `POSTGRES_MIGRATIONS_RUN` (default `false`).
- Migration creation, execution and rollback verified; temporary migration and table removed.
- Database integration test and existing backend tests pass.
- Existing health endpoint and Swagger documentation remain functional.
- No business tables or unrelated infrastructure introduced.
- All completed phase changes are committed.
- Store this guide in `wiki/implementation/03_DATABASE_SETUP.md` and update `wiki/CHAT_CONTEXT.md` with verified progress, actual versions, TypeORM decision and relevant commits. Record Yarn and Swagger in the design and plan if not already updated.

## 7. Next Feature

Feature 04 — Blockchain Engine Setup (`04_BLOCKCHAIN_ENGINE_SETUP.md`).

Initialize the Go blockchain management engine and its internal REST API only after Feature 03 is verified. Docker SDK integration belongs to Feature 05; frontend setup belongs to Feature 06. Business database tables will be introduced through migrations as their corresponding features are implemented.
