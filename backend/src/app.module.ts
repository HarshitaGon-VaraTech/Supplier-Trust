import { Module } from '@nestjs/common';
import { CqrsModule } from '@nestjs/cqrs';
import { HealthModule } from './modules/health/health.module';
import { DatabaseModule } from './configurations/database/database.module';

@Module({
  imports: [CqrsModule, HealthModule, DatabaseModule],
})
export class AppModule {}
