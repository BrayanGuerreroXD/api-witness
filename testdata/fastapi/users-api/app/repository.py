from dataclasses import dataclass, replace

from .schemas import Role


@dataclass(frozen=True)
class User:
    id: int
    name: str
    email: str
    role: Role


class UserRepository:
    def __init__(self) -> None:
        self._users: dict[int, User] = {}
        self._last_id = 0

    def find_all(self) -> list[User]:
        return list(self._users.values())

    def find_by_id(self, user_id: int) -> User | None:
        return self._users.get(user_id)

    def find_by_email(self, email: str) -> User | None:
        matches = (u for u in self._users.values() if u.email.lower() == email.lower())
        return next(matches, None)

    def save(self, user: User) -> User:
        if user.id == 0:
            self._last_id += 1
            user = replace(user, id=self._last_id)
        self._users[user.id] = user
        return user

    def delete(self, user_id: int) -> None:
        self._users.pop(user_id, None)
