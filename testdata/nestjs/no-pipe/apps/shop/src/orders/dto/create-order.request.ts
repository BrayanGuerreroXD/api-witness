import { IsInt, IsNotEmpty, IsString, Max, Min } from 'class-validator';

export class CreateOrderRequest {
  @IsString()
  @IsNotEmpty()
  item: string;

  @IsInt()
  @Min(1)
  @Max(100)
  quantity: number;
}
