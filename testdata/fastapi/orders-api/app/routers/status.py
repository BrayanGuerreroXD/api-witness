from fastapi import APIRouter

from ..schemas import ServiceStatus

router = APIRouter()


@router.get("/status")
@router.get("/health")
def read_status() -> ServiceStatus:
    return ServiceStatus(state="up")
