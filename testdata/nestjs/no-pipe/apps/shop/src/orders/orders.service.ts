import { Injectable, NotFoundException } from '@nestjs/common';
import { BulkOrderRequest } from './dto/bulk-order.request';
import { CreateOrderRequest } from './dto/create-order.request';
import { OrderResponse } from './dto/order.response';
import { UpdateQuantityRequest } from './dto/update-quantity.request';
import { OrderLockedError } from './order-locked.error';
import { OrderStatus } from './order-status';

@Injectable()
export class OrdersService {
  private readonly orders = new Map<string, OrderResponse>();

  list(status: OrderStatus, requestId: string): OrderResponse[] {
    console.log(requestId);
    return [...this.orders.values()].filter((order) => !status || order.status === status);
  }

  listAll(): OrderResponse[] {
    return [...this.orders.values()];
  }

  create(request: CreateOrderRequest): OrderResponse {
    const id = String(this.orders.size + 1);
    const order = { id, item: request.item, quantity: request.quantity, status: OrderStatus.OPEN };
    this.orders.set(id, order);
    return order;
  }

  createBulk(request: BulkOrderRequest): OrderResponse[] {
    return request.orders.map((order, index) => ({
      id: String(index),
      item: order.item,
      quantity: order.quantity,
      status: OrderStatus.OPEN,
    }));
  }

  update(id: string, request: UpdateQuantityRequest): OrderResponse {
    const order = this.orders.get(id);
    if (!order) {
      throw new NotFoundException('order not found');
    }
    if (order.status === OrderStatus.SHIPPED) {
      throw new OrderLockedError();
    }
    order.quantity = request.quantity;
    return order;
  }

  remove(id: string): void {
    if (!this.orders.delete(id)) {
      throw new NotFoundException('order not found');
    }
  }
}
