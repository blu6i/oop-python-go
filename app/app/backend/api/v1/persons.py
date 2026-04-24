from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.person import person as crud_person
from app.backend.schemes.person import PersonCreate, PersonRead, PersonUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/persons',
    tags=['persons']
)

@router.get('/{id}', response_model=PersonRead)
async def get_person(id: int, db: Session):
    obj = await crud_person.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Person not found")
    return obj

@router.get('/', response_model=list[PersonRead])
async def get_persons(db: Session, skip: int = 0, limit: int = 100):
    return await crud_person.get_all(db, skip=skip, limit=limit)

@router.post('/', response_model=PersonRead, status_code=status.HTTP_201_CREATED)
async def create_person(person_in: PersonCreate, db: Session):
    try:
        return await crud_person.create(db, obj_in=person_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{id}', response_model=PersonRead)
async def update_person(id: int, person_in: PersonUpdate, db: Session):
    obj = await crud_person.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Person not found")
    try:
        return await crud_person.update(db, db_obj=obj, obj_in=person_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_person(id: int, db: Session):
    try:
        await crud_person.remove(db, id=id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
