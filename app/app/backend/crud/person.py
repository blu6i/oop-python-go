from typing import Any, Optional
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.exc import SQLAlchemyError

from app.backend.models.person import Person
from app.backend.schemes.person import PersonCreate, PersonUpdate
from app.backend.crud.base import CRUDBase, DatabaseError


class CRUDPerson(CRUDBase[Person, PersonCreate, PersonUpdate]):
    async def get_by_id(self, db: AsyncSession, id: int) -> Optional[Person]:
        try:
            result = await db.execute(select(Person).where(Person.id == id))
            return result.scalar_one_or_none()
        except SQLAlchemyError as e:
            raise DatabaseError(f"Database error while fetching Person: {str(e)}")


person = CRUDPerson(Person)
