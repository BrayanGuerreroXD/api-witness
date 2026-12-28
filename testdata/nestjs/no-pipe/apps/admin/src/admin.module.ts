import { Module } from '@nestjs/common';
import { HealthController } from './health.controller';
import { OperatorController } from './operator.controller';

@Module({
  controllers: [HealthController, OperatorController],
})
export class AdminModule {}
