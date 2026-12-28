import { PickType } from '@nestjs/mapped-types';
import { CreateOrderRequest } from './create-order.request';

export class UpdateQuantityRequest extends PickType(CreateOrderRequest, ['quantity'] as const) {}
