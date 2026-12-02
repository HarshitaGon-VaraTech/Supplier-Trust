import { Module } from '@nestjs/common';
import { CqrsModule } from '@nestjs/cqrs';
import { HealthController } from './presentation/health.controller';
import { GetHealthQueryHandler } from './application/queries/get-health.query';

@Module({
  imports: [CqrsModule],
  controllers: [HealthController],
  providers: [GetHealthQueryHandler],
})
export class HealthModule {}
