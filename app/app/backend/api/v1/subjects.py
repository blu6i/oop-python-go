from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.subject import subject as crud_subject
from app.backend.schemes.subject import SubjectCreate, SubjectRead, SubjectUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/subjects',
    tags=['subjects']
)

@router.get('/{id}', response_model=SubjectRead)
async def get_subject(id: int, db: Session):
    obj = await crud_subject.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Subject not found")
    return obj

@router.get('/', response_model=list[SubjectRead])
async def get_subjects(db: Session, skip: int = 0, limit: int = 100):
    return await crud_subject.get_all(db, skip=skip, limit=limit)

@router.post('/', response_model=SubjectRead, status_code=status.HTTP_201_CREATED)
async def create_subject(subject_in: SubjectCreate, db: Session):
    try:
        return await crud_subject.create(db, obj_in=subject_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{id}', response_model=SubjectRead)
async def update_subject(id: int, subject_in: SubjectUpdate, db: Session):
    obj = await crud_subject.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Subject not found")
    try:
        return await crud_subject.update(db, db_obj=obj, obj_in=subject_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_subject(id: int, db: Session):
    try:
        await crud_subject.remove(db, id=id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
