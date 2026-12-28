from .repository import User, UserRepository
from .schemas import CreateUserRequest, UpdateUserRequest


class DuplicateEmailError(Exception):
    pass


class UserService:
    def __init__(self, repository: UserRepository) -> None:
        self.repository = repository

    def list_all(self) -> list[User]:
        return self.repository.find_all()

    def find(self, user_id: int) -> User | None:
        return self.repository.find_by_id(user_id)

    def register(self, request: CreateUserRequest) -> User:
        if self.repository.find_by_email(request.email) is not None:
            raise DuplicateEmailError(request.email)
        return self.repository.save(User(0, request.name, request.email, request.role))

    def update(self, current: User, request: UpdateUserRequest) -> User:
        owner = self.repository.find_by_email(request.email)
        if owner is not None and owner.id != current.id:
            raise DuplicateEmailError(request.email)
        return self.repository.save(User(current.id, request.name, request.email, request.role))

    def delete(self, user: User) -> None:
        self.repository.delete(user.id)


_repository = UserRepository()


def get_user_service() -> UserService:
    return UserService(_repository)
