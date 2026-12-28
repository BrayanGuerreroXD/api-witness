from typing import Annotated

from fastapi import Depends, HTTPException, status
from fastapi.security import OAuth2PasswordBearer

oauth2_scheme = OAuth2PasswordBearer(tokenUrl="token")


def require_user(token: Annotated[str, Depends(oauth2_scheme)]) -> str:
    if not token.startswith("user-"):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unknown token")
    return token
