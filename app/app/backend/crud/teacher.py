import typing
from sqlalchemy import insert, select
from sqlalchemy.orm import selectinload
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.exc import IntegrityError, SQLAlchemyError

from app.backend.models.teacher import Teacher
from app.backend.schemes.teacher import TeacherCreate, TeacherUpdate
from app.backend.crud.base import CRUDBase, DatabaseError, IntegrityDatabaseError


class CRUDTeacher(CRUDBase[Teacher, TeacherCreate, TeacherUpdate]):
    async def get(self, db: AsyncSession, id: typing.Any) -> Teacher | None:
        try:
            result = await db.execute(
                select(Teacher)
                .options(selectinload(Teacher.subjects))
                .where(Teacher.person_id == id)
            )
            return result.scalar_one_or_none()
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching Teacher: {str(e)}")

    async def get_all(self, db: AsyncSession, skip: int = 0, limit: int = 100) -> typing.List[Teacher]:
        try:
            result = await db.execute(
                select(Teacher)
                .options(selectinload(Teacher.subjects))
                .offset(skip)
                .limit(limit)
            )
            return list(result.scalars().all())
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching Teacher list: {str(e)}")


teacher = CRUDTeacher(Teacher)
