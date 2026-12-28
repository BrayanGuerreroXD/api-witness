from fastapi import Request
from fastapi.responses import JSONResponse


class OutOfStockError(Exception):
    pass


def handle_out_of_stock(request: Request, error: OutOfStockError) -> JSONResponse:
    return JSONResponse(status_code=409, content={"error": "out of stock"})
