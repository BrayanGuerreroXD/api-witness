import { Body, Controller, Post } from '@nestjs/common';
import { OperatorRequest } from './operator.request';

@Controller('operators')
export class OperatorController {
  @Post()
  create(
    @Body() request: OperatorRequest,
  ): void {
    console.log(request.login);
  }
}
