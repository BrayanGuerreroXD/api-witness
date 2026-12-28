from fastapi import FastAPI, HTTPException, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

legacy_app = FastAPI()


def pick_status(error: RequestValidationError) -> int:
    return 400 if error.body else 422


def computed_status(request: Request, error: RequestValidationError) -> JSONResponse:
    return JSONResponse(status_code=pick_status(error), content={})


def same_status(request: Request, error: HTTPException) -> JSONResponse:
    return JSONResponse(status_code=error.status_code, content={})


legacy_app.add_exception_handler(RequestValidationError, computed_status)
legacy_app.add_exception_handler(HTTPException, same_status)


@legacy_app.get("/items/{item_id}")
def read_item(item_id: int) -> None:
    if item_id < 1:
        raise HTTPException(status_code=404, detail="item not found")
