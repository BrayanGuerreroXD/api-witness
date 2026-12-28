import { OrderStatus } from '../order-status';

export class OrderResponse {
  id: string;
  item: string;
  quantity: number;
  status: OrderStatus;
}
