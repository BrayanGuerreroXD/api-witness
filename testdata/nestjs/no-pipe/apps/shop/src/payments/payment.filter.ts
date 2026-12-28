import { ArgumentsHost, Catch, ExceptionFilter } from '@nestjs/common';
import { Response } from 'express';
import { PaymentError } from './payment.error';

@Catch(PaymentError)
export class PaymentFilter implements ExceptionFilter {
  catch(exception: PaymentError, host: ArgumentsHost): void {
    const response = host.switchToHttp().getResponse<Response>();
    response.status(exception.status).json({ message: exception.message });
  }
}
