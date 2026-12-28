from fastapi import FastAPI

from .routers import admin, billing, catalog, quotes
from .routers.plugins import discover_routers
from .settings import settings

app = FastAPI(title="Catalog")
app.include_router(catalog.router, prefix="/api")
app.include_router(quotes.router, prefix="/api")
app.include_router(billing.router, prefix="/api")
app.include_router(admin.router, prefix=settings.admin_prefix)

for plugin_router in discover_routers():
    app.include_router(plugin_router, prefix="/api")
