import { GetHealthQueryHandler } from './get-health.query';

describe('GetHealthQueryHandler', () => {
  it('returns the application health status', async () => {
    const handler = new GetHealthQueryHandler();
    await expect(handler.execute()).resolves.toEqual({ status: 'ok' });
  });
});
