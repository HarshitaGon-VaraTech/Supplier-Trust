import { MigrationInterface, QueryRunner } from 'typeorm';

export class VerifyMigrationSetup1796297561323 implements MigrationInterface {
  public async up(queryRunner: QueryRunner): Promise<void> {
    await queryRunner.query(
      'CREATE TABLE migration_setup_check (id integer PRIMARY KEY)',
    );
  }

  public async down(queryRunner: QueryRunner): Promise<void> {
    await queryRunner.query('DROP TABLE IF EXISTS migration_setup_check');
  }
}
