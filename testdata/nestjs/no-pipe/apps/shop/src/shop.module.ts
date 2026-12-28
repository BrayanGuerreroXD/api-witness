import { Module } from '@nestjs/common';
import { ConfigModule } from '@nestjs/config';
import { ExportModule } from './exports/export.module';
import { HealthController } from './common/health.controller';
import { OrdersController } from './orders/orders.controller';
import { OrdersService } from './orders/orders.service';
import { PaymentsController } from './payments/payments.controller';
import { ReportsController } from './reports/reports.controller';

@Module({
  imports: [ConfigModule.forRoot(), ExportModule.register({ format: 'csv' })],
  controllers: [HealthController, OrdersController, PaymentsController, ReportsController],
  providers: [OrdersService],
})
export class ShopModule {}
