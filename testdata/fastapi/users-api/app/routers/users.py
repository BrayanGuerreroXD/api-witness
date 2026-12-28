from typing import Annotated

from fastapi import APIRouter, Depends, HTTPException

from ..schemas import CreateUserRequest, PageResponse, UpdateUserRequest, UserResponse
from ..service import UserService, get_user_service

router = APIRouter(prefix="/users")

ServiceDependency = Annotated[UserService, Depends(get_user_service)]


@router.get("")
def list_users(
    service: ServiceDependency,
    page: int = 0,
    size: int = 20,
) -> PageResponse[UserResponse]:
    users = service.list_all()
    items = [
        UserResponse(id=user.id, name=user.name, email=user.email, role=user.role)
        for user in users[page * size : page * size + size]
    ]
    return PageResponse[UserResponse](items=items, page=page, total=len(users))


@router.post("", status_code=201)
def create_user(
    request: CreateUserRequest,
    service: ServiceDependency,
) -> UserResponse:
    user = service.register(request)
    return UserResponse(id=user.id, name=user.name, email=user.email, role=user.role)


@router.get("/{id}")
def get_user(
    id: int,
    service: ServiceDependency,
) -> UserResponse:
    user = service.find(id)
    if user is None:
        raise HTTPException(status_code=404, detail="user not found")
    return UserResponse(id=user.id, name=user.name, email=user.email, role=user.role)


@router.put("/{id}")
def update_user(
    id: int,
    request: UpdateUserRequest,
    service: ServiceDependency,
) -> UserResponse:
    current = service.find(id)
    if current is None:
        raise HTTPException(status_code=404, detail="user not found")
    user = service.update(current, request)
    return UserResponse(id=user.id, name=user.name, email=user.email, role=user.role)


@router.delete("/{id}", status_code=204)
def delete_user(
    id: int,
    service: ServiceDependency,
) -> None:
    user = service.find(id)
    if user is None:
        raise HTTPException(status_code=404, detail="user not found")
    service.delete(user)
