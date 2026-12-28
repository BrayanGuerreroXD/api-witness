from fastapi import APIRouter

from ..schemas import ItemDto
from ..settings import settings

router = APIRouter(prefix="/catalog")

_items: dict[str, ItemDto] = {}


def list_items() -> list[ItemDto]:
    return list(_items.values())


def report() -> dict[str, int]:
    return {"items": len(_items)}


router.add_api_route("/items", list_items, methods=["GET"])
router.add_api_route(settings.report_path, report, methods=["GET"])


@router.put("/items/{sku}")
def save_item(
    sku: str,
    item: ItemDto,
) -> ItemDto:
    _items[sku] = item
    return item
