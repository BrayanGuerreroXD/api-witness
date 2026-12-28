import os


class Settings:
    admin_prefix: str = os.getenv("ADMIN_PREFIX", "/admin")
    report_path: str = "/report"


settings = Settings()
