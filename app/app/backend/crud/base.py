from typing import Any, Dict, Generic, List, Type, TypeVar, Union
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.exc import IntegrityError, SQLAlchemyError
from pydantic import BaseModel

from app.backend.models.base import Base


ModelType = TypeVar("ModelType", bound=Base)
CreateSchemaType = TypeVar("CreateSchemaType", bound=BaseModel)
UpdateSchemaType = TypeVar("UpdateSchemaType", bound=BaseModel)


class DatabaseError(Exception):
    pass


class NotFoundError(DatabaseError):
    pass


class IntegrityDatabaseError(DatabaseError):
    pass


class CRUDBase(Generic[ModelType, CreateSchemaType, UpdateSchemaType]):
    def __init__(self, model: Type[ModelType]):
        """
        CRUD object with default methods to Create, Read, Update, Delete (CRUD).
        """
        self.model = model

    async def get(self, db: AsyncSession, id: Any) -> ModelType | None:
        try:
            result = await db.execute(select(self.model).where(self.model.id == id))
            return result.scalar_one_or_none()
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching {self.model.__name__}: {str(e)}")

    async def get_all(self, db: AsyncSession, skip: int = 0, limit: int = 100) -> List[ModelType]:
        try:
            result = await db.execute(select(self.model).offset(skip).limit(limit))
            return list(result.scalars().all())
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching {self.model.__name__} list: {str(e)}")

    async def create(self, db: AsyncSession, obj_in: CreateSchemaType) -> ModelType:
        obj_in_data = obj_in.model_dump()
        db_obj = self.model(**obj_in_data)
        db.add(db_obj)
        try:
            await db.commit()
            await db.refresh(db_obj)
            return db_obj
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Integrity error (e.g. unique constraint) creating {self.model.__name__}: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error while creating {self.model.__name__}: {str(e)}")

    async def update(
        self, db: AsyncSession, db_obj: ModelType, obj_in: Union[UpdateSchemaType, Dict[str, Any]]
    ) -> ModelType:
        obj_data = {c.name: getattr(db_obj, c.name) for c in self.model.__mapper__.columns}
        if isinstance(obj_in, dict):
            update_data = obj_in
        else:
            update_data = obj_in.model_dump(exclude_unset=True)
            
        for field in obj_data:
            if field in update_data:
                setattr(db_obj, field, update_data[field])
        
        db.add(db_obj)
        try:
            await db.commit()
            await db.refresh(db_obj)
            return db_obj
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Integrity error updating {self.model.__name__}: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error while updating {self.model.__name__}: {str(e)}")

    async def remove(self, db: AsyncSession, id: int) -> ModelType:
        obj = await self.get(db, id)
        if not obj:
            raise NotFoundError(f"{self.model.__name__} with id {id} not found")
        try:
            await db.delete(obj)
            await db.commit()
            return obj
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Cannot delete {self.model.__name__} due to foreign key constraints: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error while deleting {self.model.__name__}: {str(e)}")
