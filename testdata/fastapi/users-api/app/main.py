from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

from .routers import users
from .service import DuplicateEmailError

app = FastAPI(title="Users")
app.include_router(users.router, prefix="/api")


@app.exception_handler(DuplicateEmailError)
def duplicate_email(request: Request, error: DuplicateEmailError) -> JSONResponse:
    return JSONResponse(status_code=409, content={"error": "email already registered"})
