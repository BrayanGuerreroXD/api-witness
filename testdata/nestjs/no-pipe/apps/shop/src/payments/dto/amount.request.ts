import { IsPositive } from 'class-validator';

export class AmountRequest {
  @IsPositive()
  amount: number;
}
