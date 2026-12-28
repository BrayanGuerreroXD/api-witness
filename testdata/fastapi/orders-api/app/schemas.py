from typing import Annotated

from pydantic import BaseModel, Field


class NewOrder(BaseModel):
    sku: Annotated[str, Field(min_length=1, pattern=r"^[A-Z0-9-]+$")]
    quantity: Annotated[int, Field(ge=1, le=99)]
    note: str | None = None


class OrderView(BaseModel):
    id: int
    sku: str
    quantity: int
    shipped: bool = False


class ServiceStatus(BaseModel):
    state: str
