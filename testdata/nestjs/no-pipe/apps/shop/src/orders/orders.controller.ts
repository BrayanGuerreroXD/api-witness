import {
  Body,
  Controller,
  Delete,
  Get,
  Headers,
  HttpCode,
  HttpStatus,
  Param,
  Post,
  Put,
  Query,
  UseFilters,
  UseGuards,
  UsePipes,
  ValidationPipe,
  Version,
} from '@nestjs/common';
import { ApiKeyGuard } from '../common/api-key.guard';
import { BulkOrderRequest } from './dto/bulk-order.request';
import { CreateOrderRequest } from './dto/create-order.request';
import { OrderResponse } from './dto/order.response';
import { UpdateQuantityRequest } from './dto/update-quantity.request';
import { GoneFilter } from './gone.filter';
import { OrderLockedFilter } from './order-locked.filter';
import { OrderStatus } from './order-status';
import { OrdersService } from './orders.service';

@Controller({ path: 'orders', version: '1' })
@UseGuards(ApiKeyGuard)
@UseFilters(OrderLockedFilter)
export class OrdersController {
  constructor(private readonly ordersService: OrdersService) {}

  @Get()
  list(
    @Query('status') status: OrderStatus,
    @Headers('x-request-id') requestId: string,
  ): OrderResponse[] {
    return this.ordersService.list(status, requestId);
  }

  @Get()
  @Version('2')
  listAll(): OrderResponse[] {
    return this.ordersService.listAll();
  }

  @Post()
  @UsePipes(new ValidationPipe())
  create(
    @Body() request: CreateOrderRequest,
  ): OrderResponse {
    return this.ordersService.create(request);
  }

  @Post('bulk')
  @UsePipes(new ValidationPipe({ errorHttpStatusCode: HttpStatus.UNPROCESSABLE_ENTITY }))
  createBulk(
    @Body() request: BulkOrderRequest,
  ): OrderResponse[] {
    return this.ordersService.createBulk(request);
  }

  @Put(':id')
  update(
    @Param('id') id: string,
    @Body() request: UpdateQuantityRequest,
  ): OrderResponse {
    return this.ordersService.update(id, request);
  }

  @Delete(':id')
  @HttpCode(204)
  @UseFilters(GoneFilter)
  remove(
    @Param('id') id: string,
  ): void {
    this.ordersService.remove(id);
  }
}
