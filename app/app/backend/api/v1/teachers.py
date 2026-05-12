from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.teacher import teacher as crud_teacher
from app.backend.schemes.teacher import TeacherCreate, TeacherRead, TeacherUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/teachers',
    tags=['teachers']
)

@router.get('/{person_id}', response_model=TeacherRead)
async def get_teacher(person_id: int, db: Session):
    obj = await crud_teacher.get(db, person_id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Преподаватель не найден")
    return obj

@router.get('/', response_model=list[TeacherRead])
async def get_teachers(db: Session):
    return await crud_teacher.get_all(db)

@router.post('/', response_model=TeacherRead, status_code=status.HTTP_201_CREATED)
async def create_teacher(teacher_in: TeacherCreate, db: Session):
    try:
        obj = await crud_teacher.create(db, obj_in=teacher_in)
        return await crud_teacher.get(db, obj.person_id)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{person_id}', response_model=TeacherRead)
async def update_teacher(person_id: int, teacher_in: TeacherUpdate, db: Session):
    obj = await crud_teacher.get(db, person_id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Преподаватель не найден")
    try:
        return await crud_teacher.update(db, db_obj=obj, obj_in=teacher_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{person_id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_teacher(person_id: int, db: Session):
    try:
        await crud_teacher.remove(db, id=person_id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
