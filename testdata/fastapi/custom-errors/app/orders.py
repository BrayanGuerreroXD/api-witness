from fastapi import APIRouter
from pydantic import BaseModel

from .errors import OutOfStockError

router = APIRouter()


class NewOrder(BaseModel):
    quantity: int


@router.post("/orders", status_code=201)
def create_order(order: NewOrder) -> None:
    if order.quantity > 10:
        raise OutOfStockError()
