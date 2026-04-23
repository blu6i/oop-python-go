import typing
from sqlalchemy import insert, select
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.exc import IntegrityError, SQLAlchemyError

from app.backend.models.teacher import Teacher
from app.backend.schemes.teacher import TeacherCreate, TeacherUpdate
from app.backend.crud.base import CRUDBase, DatabaseError, IntegrityDatabaseError


class CRUDTeacher(CRUDBase[Teacher, TeacherCreate, TeacherUpdate]):
    async def get(self, db: AsyncSession, id: typing.Any) -> Teacher | None:
        try:
            result = await db.execute(select(Teacher).where(Teacher.person_id == id))
            return result.scalar_one_or_none()
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching Teacher: {str(e)}")


teacher = CRUDTeacher(Teacher)
