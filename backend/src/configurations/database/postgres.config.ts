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
