import { IsNotEmpty, IsString } from 'class-validator';

export class OperatorRequest {
  @IsString()
  @IsNotEmpty()
  login: string;
}
