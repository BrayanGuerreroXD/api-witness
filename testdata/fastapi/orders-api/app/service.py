from fastapi import HTTPException, status

from .schemas import NewOrder, OrderView

_orders: dict[int, OrderView] = {}


def all_orders(limit: int) -> list[OrderView]:
    return list(_orders.values())[:limit]


def find_order(order_id: int) -> OrderView:
    order = _orders.get(order_id)
    if order is None:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="order not found")
    return order


def add_order(new: NewOrder) -> OrderView:
    order = OrderView(id=len(_orders) + 1, sku=new.sku, quantity=new.quantity)
    _orders[order.id] = order
    return order


def cancel_order(order_id: int) -> None:
    order = find_order(order_id)
    if order.shipped:
        raise HTTPException(status_code=status.HTTP_409_CONFLICT, detail="order already shipped")
    del _orders[order_id]
