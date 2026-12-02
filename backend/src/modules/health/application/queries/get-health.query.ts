import { IQueryHandler, QueryHandler } from '@nestjs/cqrs';

export class GetHealthQuery {}

@QueryHandler(GetHealthQuery)
export class GetHealthQueryHandler implements IQueryHandler<GetHealthQuery> {
  execute(): Promise<{ status: string }> {
    return Promise.resolve({ status: 'ok' });
  }
}
