import { Controller, Get } from '@nestjs/common';
import { QueryBus } from '@nestjs/cqrs';
import { GetHealthQuery } from '../application/queries/get-health.query';
import { ApiOkResponse, ApiOperation, ApiTags } from '@nestjs/swagger';

@ApiTags('Health')
@Controller('health')
export class HealthController {
  constructor(private readonly queryBus: QueryBus) {}

  @Get()
  @ApiOperation({ summary: `Check application health` })
  @ApiOkResponse({
    description: 'Application is responding',
    schema: {
      type: 'object',
      properties: {
        status: {
          type: 'string',
          example: 'ok',
        },
      },
      required: ['status'],
    },
  })
  check(): Promise<{ status: string }> {
    return this.queryBus.execute<GetHealthQuery, { status: string }>(
      new GetHealthQuery(),
    );
  }
}
