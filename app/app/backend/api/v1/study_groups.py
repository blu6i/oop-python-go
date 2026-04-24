from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.study_group import study_group as crud_study_group
from app.backend.schemes.study_group import StudyGroupCreate, StudyGroupRead, StudyGroupUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/study-groups',
    tags=['study-groups']
)

@router.get('/{id}', response_model=StudyGroupRead)
async def get_study_group(id: int, db: Session):
    obj = await crud_study_group.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="StudyGroup not found")
    return obj

@router.get('/', response_model=list[StudyGroupRead])
async def get_study_groups(db: Session, skip: int = 0, limit: int = 100):
    return await crud_study_group.get_all(db, skip=skip, limit=limit)

@router.post('/', response_model=StudyGroupRead, status_code=status.HTTP_201_CREATED)
async def create_study_group(group_in: StudyGroupCreate, db: Session):
    try:
        return await crud_study_group.create(db, obj_in=group_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{id}', response_model=StudyGroupRead)
async def update_study_group(id: int, group_in: StudyGroupUpdate, db: Session):
    obj = await crud_study_group.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="StudyGroup not found")
    try:
        return await crud_study_group.update(db, db_obj=obj, obj_in=group_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_study_group(id: int, db: Session):
    try:
        await crud_study_group.remove(db, id=id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
