import { IsNotEmpty, IsString } from 'class-validator';

export class CardRequest {
  @IsString()
  @IsNotEmpty()
  token: string;
}
