from typing import Annotated

from acme_billing import Invoice, load_invoice
from acme_tenancy import current_tenant
from fastapi import APIRouter, Depends

router = APIRouter()


@router.get("/invoices/{number}", response_model=Invoice)
def get_invoice(
    number: int,
    tenant: Annotated[str, Depends(current_tenant)],
):
    return load_invoice(tenant, number)
