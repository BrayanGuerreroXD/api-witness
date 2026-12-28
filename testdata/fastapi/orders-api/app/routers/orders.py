from typing import Annotated

from fastapi import APIRouter, Depends, Header, Query, status

from ..schemas import NewOrder, OrderView
from ..security import require_user
from ..service import add_order, all_orders, cancel_order, find_order

router = APIRouter(prefix="/orders", dependencies=[Depends(require_user)])


@router.get("", response_model=list[OrderView])
def list_orders(
    limit: Annotated[int, Query(ge=1, le=100)] = 20,
    x_request_id: Annotated[str | None, Header()] = None,
):
    return all_orders(limit)


@router.get("/{order_id}", response_model=OrderView)
def read_order(
    order_id: int,
):
    return find_order(order_id)


@router.post("", status_code=status.HTTP_201_CREATED, response_model=OrderView)
def create_order(
    order: NewOrder,
):
    return add_order(order)


@router.delete("/{order_id}", status_code=status.HTTP_204_NO_CONTENT)
def delete_order(
    order_id: int,
):
    cancel_order(order_id)
