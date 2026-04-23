from pydantic_settings import BaseSettings, SettingsConfigDict
from pydantic import BaseModel
    

class LogSettings(BaseModel):
    log_level: str
    log_rotation: str
    log_retention: str
    # -----------------------------
    # Формат логов
    # -----------------------------
    # time - время события
    # level - уровень логирования
    # file - файл, где произошёл лог
    # line - строка
    # message - сообщение
    log_format: str = (
            "<green>{time:YYYY-MM-DD HH:mm:ss}</green> | "
            "<level>{level}</level> | "
            "<cyan>{file}</cyan>:<cyan>{line}</cyan> | "
            "<level>{message}</level>"
        )


class DBSettigns(BaseModel):    
    postgres_user: str
    postgres_password: str
    postgres_db: str
    postgres_port: int
    postgres_host: str
    echo: bool = False
    echo_pool: bool = False
    pool_size: int = 50
    max_overflow: int = 10

    naming_convention: dict[str, str] = {
        "ix": "ix_%(column_0_label)s",
        "uq": "uq_%(table_name)s_%(column_0_N_name)s",
        "ck": "ck_%(table_name)s_%(constraint_name)s",
        "fk": "fk_%(table_name)s_%(column_0_name)s_%(referred_table_name)s",
        "pk": "pk_%(table_name)s",
    }
    
    @property
    def get_db(self):
        return f'postgresql+asyncpg://{self.postgres_user}:{self.postgres_password}@{self.postgres_host}:{self.postgres_port}/{self.postgres_db}'

class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_file=".env",
        env_nested_delimiter="__",
        json_file=None,
    )
    db: DBSettigns
    log: LogSettings
       
 
settings = Settings()