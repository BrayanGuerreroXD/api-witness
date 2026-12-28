import { ArgumentsHost, Catch, ExceptionFilter } from '@nestjs/common';
import { Response } from 'express';
import { OrderLockedError } from './order-locked.error';

@Catch(OrderLockedError)
export class OrderLockedFilter implements ExceptionFilter {
  catch(exception: OrderLockedError, host: ArgumentsHost): void {
    const response = host.switchToHttp().getResponse<Response>();
    response.status(423).json({ message: 'order is locked' });
  }
}
