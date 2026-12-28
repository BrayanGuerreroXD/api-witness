import {
  Body,
  Controller,
  Delete,
  Get,
  HttpCode,
  HttpStatus,
  NotFoundException,
  Param,
  Post,
  Put,
  Query,
} from '@nestjs/common';
import { CreateUserRequest } from './dto/create-user.request';
import { PageResponse } from './dto/page.response';
import { UpdateUserRequest } from './dto/update-user.request';
import { UserResponse } from './dto/user.response';
import { UserService } from './user.service';

@Controller('users')
export class UserController {
  constructor(private readonly userService: UserService) {}

  @Get()
  list(
    @Query('page') page: number = 0,
    @Query('size') size: number = 20,
  ): PageResponse<UserResponse> {
    const users = this.userService.list();
    const start = (page || 0) * (size || 20);
    const items = users.slice(start, start + (size || 20));
    return { items, page: page || 0, total: users.length };
  }

  @Post()
  create(
    @Body() request: CreateUserRequest,
  ): UserResponse {
    return this.userService.register(request);
  }

  @Get(':id')
  get(
    @Param('id') id: number,
  ): UserResponse {
    const user = this.userService.find(id);
    if (!user) {
      throw new NotFoundException('user not found');
    }
    return user;
  }

  @Put(':id')
  update(
    @Param('id') id: number,
    @Body() request: UpdateUserRequest,
  ): UserResponse {
    const current = this.userService.find(id);
    if (!current) {
      throw new NotFoundException('user not found');
    }
    return this.userService.update(current, request);
  }

  @Delete(':id')
  @HttpCode(HttpStatus.NO_CONTENT)
  delete(
    @Param('id') id: number,
  ): void {
    const user = this.userService.find(id);
    if (!user) {
      throw new NotFoundException('user not found');
    }
    this.userService.delete(user);
  }
}
