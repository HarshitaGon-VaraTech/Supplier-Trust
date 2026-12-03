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
