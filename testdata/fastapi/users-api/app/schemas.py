from enum import Enum
from typing import Annotated, Generic, TypeVar

from pydantic import BaseModel, EmailStr, Field

T = TypeVar("T")


class Role(str, Enum):
    ADMIN = "ADMIN"
    MEMBER = "MEMBER"


class AddressRequest(BaseModel):
    street: Annotated[str, Field(min_length=1)]
    city: Annotated[str, Field(min_length=1, max_length=60)]


class CreateUserRequest(BaseModel):
    name: Annotated[str, Field(min_length=2, max_length=100)]
    email: EmailStr
    role: Role
    address: AddressRequest | None = None


class UpdateUserRequest(BaseModel):
    name: str = Field(min_length=2, max_length=100)
    email: EmailStr
    role: Role


class UserResponse(BaseModel):
    id: int
    name: str
    email: str
    role: Role


class PageResponse(BaseModel, Generic[T]):
    items: list[T]
    page: int
    total: int
