from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.university import university as crud_university
from app.backend.schemes.university import UniversityCreate, UniversityRead, UniversityUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/universities',
    tags=['universities']
)

@router.get('/{id}', response_model=UniversityRead)
async def get_university(id: int, db: Session):
    obj = await crud_university.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="University not found")
    return obj

@router.get('/', response_model=list[UniversityRead])
async def get_universities(db: Session, skip: int = 0, limit: int = 100):
    return await crud_university.get_all(db, skip=skip, limit=limit)

@router.post('/', response_model=UniversityRead, status_code=status.HTTP_201_CREATED)
async def create_university(university_in: UniversityCreate, db: Session):
    try:
        return await crud_university.create(db, obj_in=university_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{id}', response_model=UniversityRead)
async def update_university(id: int, university_in: UniversityUpdate, db: Session):
    obj = await crud_university.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="University not found")
    try:
        return await crud_university.update(db, db_obj=obj, obj_in=university_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_university(id: int, db: Session):
    try:
        await crud_university.remove(db, id=id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
