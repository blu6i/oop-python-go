from pydantic_settings import BaseSettings, SettingsConfigDict
from pydantic import BaseModel


class JWTToken(BaseModel):
    token: str
    algorithm: str
    
    @property
    def get_algorithm(self):
        return self.algorithm
    
    @property
    def get_token(self):
        return self.token
    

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


class RedisSettings(BaseModel):
    redis_host: str
    redis_port: int
    redis_db: int = 0
    redis_password: str | None = None

    @property
    def get_redis_url(self):
        password = f":{self.redis_password}@" if self.redis_password else ""
        return f"redis://{password}{self.redis_host}:{self.redis_port}/{self.redis_db}"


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

class Cors(BaseModel):
    allowed_origins: list[str] = ['*'] # Разрешенные домены
    allow_credentials: bool = False # Разрешение передачи учетных данных в запросы
    allow_methods: list[str] = ["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"] # Разрешенные методы
    allow_headers: list[str] = ['*'] # Разрешенные заголовки
    
class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_file=".env",
        env_nested_delimiter="__",
        json_file=None,
    )
    db: DBSettigns
    log: LogSettings
    redis: RedisSettings
    jwt: JWTToken
    cors: Cors
       
 
settings = Settings()