import { Body, Controller, Post, UseFilters } from '@nestjs/common';
import { PaymentRequest } from './dto/payment.request';
import { PaymentError } from './payment.error';
import { PaymentFilter } from './payment.filter';

@Controller('payments')
export class PaymentsController {
  @Post()
  @UseFilters(PaymentFilter)
  pay(
    @Body() request: PaymentRequest,
  ): void {
    if (request.amount > 1000) {
      throw new PaymentError(402);
    }
  }
}
