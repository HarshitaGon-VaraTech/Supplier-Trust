import { Module } from '@nestjs/common';
import { CqrsModule } from '@nestjs/cqrs';
import { HealthModule } from './modules/health/health.module';

@Module({
  imports: [CqrsModule, HealthModule],
})
export class AppModule {}
