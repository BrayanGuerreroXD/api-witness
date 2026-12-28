from importlib import import_module
from pkgutil import iter_modules

from fastapi import APIRouter


def discover_routers() -> list[APIRouter]:
    package = import_module("app")
    names = [m.name for m in iter_modules(package.__path__) if m.name.startswith("plugin_")]
    return [import_module(f"app.{name}").router for name in names]
