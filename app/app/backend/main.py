"""
Главное приложение FastAPI с безопасностью.

Для запуска:
    python -m uvicorn app.backend.apps:app --reload --host 0.0.0.0 --port 8000

Для Docker:
    docker build -t api-secure .
    docker run -p 8000:8000 api-secure
"""

from fastapi import FastAPI, Depends
from fastapi.middleware.cors import CORSMiddleware
from contextlib import asynccontextmanager
from app.backend.core.settings import settings
from app.backend.core.logger import logger
from app.backend.core.database import async_db
from app.backend import api


# Инициализация БД при запуске приложения
@asynccontextmanager
async def lifespan(app: FastAPI):
    """Управление жизненным циклом приложения"""
    # Startup
    logger.info("🚀 Secure API запущено")
    health = await async_db.healthcheck()
    if not health:
        logger.error("❌ Ошибка подключения к БД!")
    else:
        logger.info("✅ БД подключена успешно")
    
    yield
    
    # Shutdown
    logger.info("🛑 Secure API остановлено")
    await async_db.dispose()


# Создание приложения FastAPI
app = FastAPI(
    title="🔒 Secure API",
    description="Защищенный API с JWT аутентификацией и CORS",
    version="1.0.0",
    docs_url="/docs",           # Swagger UI
    redoc_url="/redoc",         # ReDoc
    lifespan=lifespan
)


# CORS Middleware - поддержка веб-клиентов и других приложений
app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.cors.allowed_origins,
    allow_credentials=bool(settings.cors.allow_credentials),
    allow_methods=settings.cors.allow_methods,
    allow_headers=settings.cors.allow_headers,
)


# Подключение маршрутов
app.include_router(auth.router, prefix="/api/v1")
app.include_router(users.router, prefix="/api/v1")


# Хелс-чек
@app.get("/health", tags=["Health"])
async def health_check():
    """
    Проверка здоровья приложения.
    
    Может использоваться сервисом мониторинга или load balancer'ом.
    """
    db_health = await async_db.healthcheck()
    return {
        "status": "healthy" if db_health else "degraded",
        "message": "API работает" if db_health else "БД недоступна",
        "database": "connected" if db_health else "disconnected"
    }


# Корневая схема
@app.get("/", tags=["Info"])
async def root():
    """
    Информация об API.
    
    - Документация: `/docs` (Swagger UI)
    - ReDoc: `/redoc`
    - Health Check: `/health`
    """
    return {
        "name": "🔒 Secure API",
        "version": "1.0.0",
        "description": "Защищенный API с JWT аутентификацией",
        "docs": "/docs",
        "health": "/health"
    }


if __name__ == "__main__":
    import uvicorn
    
    uvicorn.run(
        "app.backend.apps:app",
        host="0.0.0.0",
        port=8000,
        reload=True,
        log_level="info"
    )
