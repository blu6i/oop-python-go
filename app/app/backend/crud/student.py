import typing
from sqlalchemy import insert, select
from sqlalchemy.orm import selectinload
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.exc import IntegrityError, SQLAlchemyError

from app.backend.models.student import Student
from app.backend.schemes.student import StudentCreate, StudentUpdate
from app.backend.crud.base import CRUDBase, DatabaseError, IntegrityDatabaseError


class CRUDStudent(CRUDBase[Student, StudentCreate, StudentUpdate]):
    async def get(self, db: AsyncSession, id: typing.Any) -> Student | None:
        try:
            result = await db.execute(
                select(Student)
                .options(selectinload(Student.subjects))
                .where(Student.person_id == id)
            )
            return result.scalar_one_or_none()
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching Student: {str(e)}")

    async def get_all(self, db: AsyncSession, skip: int = 0, limit: int = 100) -> typing.List[Student]:
        try:
            result = await db.execute(
                select(Student)
                .options(selectinload(Student.subjects))
                .offset(skip)
                .limit(limit)
            )
            return list(result.scalars().all())
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching Student list: {str(e)}")


student = CRUDStudent(Student)
