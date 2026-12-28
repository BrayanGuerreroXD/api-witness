import os


class Settings:
    admin_prefix: str = os.getenv("ADMIN_PREFIX", "/admin")
    report_path: str = os.getenv("REPORT_PATH", "/report")


settings = Settings()
