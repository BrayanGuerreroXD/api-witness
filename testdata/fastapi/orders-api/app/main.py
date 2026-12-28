from fastapi import FastAPI

from .routers import orders_router, status_router

app = FastAPI(title="Orders")
app.include_router(orders_router, prefix="/api")
app.include_router(status_router, prefix="/api")
