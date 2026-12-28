from typing import Annotated

from pydantic import BaseModel, Field, field_validator


class ItemDto(BaseModel):
    sku: str
    name: Annotated[str, Field(min_length=1)]
    price: Annotated[float, Field(gt=0)]

    @field_validator("sku")
    @classmethod
    def check_sku_format(cls, value: str) -> str:
        if not value.startswith("SKU-"):
            raise ValueError("unknown sku format")
        return value


class QuoteRequest(BaseModel):
    sku: str
    priority: int = 0


class QuoteDto(BaseModel):
    sku: str
