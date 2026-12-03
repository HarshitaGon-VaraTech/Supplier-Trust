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
