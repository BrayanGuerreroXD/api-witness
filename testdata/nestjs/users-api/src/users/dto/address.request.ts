import { IsNotEmpty, IsString, MaxLength } from 'class-validator';

export class AddressRequest {
  @IsString()
  @IsNotEmpty()
  street: string;

  @IsString()
  @IsNotEmpty()
  @MaxLength(60)
  city: string;
}
