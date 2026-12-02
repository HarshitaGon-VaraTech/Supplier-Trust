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
