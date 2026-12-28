from fastapi import APIRouter, Depends
from fastapi.security import HTTPBearer
from pydantic import BaseModel

from .errors import OutOfStockError

router = APIRouter()


class NewOrder(BaseModel):
    quantity: int


@router.post("/orders", status_code=201)
def create_order(order: NewOrder) -> None:
    if order.quantity > 10:
        raise OutOfStockError()


bearer = HTTPBearer()


@router.get("/account")
def read_account(credentials=Depends(bearer)) -> None:
    return None
