import { IntersectionType } from '@nestjs/mapped-types';
import { AmountRequest } from './amount.request';
import { CardRequest } from './card.request';

export class PaymentRequest extends IntersectionType(CardRequest, AmountRequest) {}
