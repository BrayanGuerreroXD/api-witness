from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

from .errors import OutOfStockError, handle_out_of_stock
from .legacy import legacy_app
from .orders import router

app = FastAPI(exception_handlers={OutOfStockError: handle_out_of_stock})
app.include_router(router)
app.mount("/legacy", legacy_app)


@app.exception_handler(RequestValidationError)
def invalid_request(request: Request, error: RequestValidationError) -> JSONResponse:
    return JSONResponse(status_code=400, content={"error": "invalid request"})
