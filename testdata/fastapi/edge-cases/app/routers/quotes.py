from fastapi import APIRouter
from fastapi.responses import JSONResponse

from ..schemas import QuoteDto, QuoteRequest

router = APIRouter()


def pick_status(priority: int) -> int:
    return 201 if priority > 0 else 202


@router.post("/quotes", response_model=QuoteDto)
def create_quote(
    request: QuoteRequest,
):
    code = pick_status(request.priority)
    return JSONResponse(status_code=code, content={"sku": request.sku})
