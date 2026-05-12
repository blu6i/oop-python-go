from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.student import student as crud_student
from app.backend.schemes.student import StudentCreate, StudentRead, StudentUpdate

from app.backend.core.logger import log

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/students',
    tags=['students']
)

@router.get('/{person_id}', response_model=StudentRead)
async def get_student(person_id: int, db: Session):
    obj = await crud_student.get(db, person_id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Студент не найден")
    return obj

@router.get('/', response_model=list[StudentRead])
async def get_students(db: Session):
    return await crud_student.get_all(db)

@router.post('/', response_model=StudentRead, status_code=status.HTTP_201_CREATED)
async def create_student(student_in: StudentCreate, db: Session):
    try:
        obj = await crud_student.create(db, obj_in=student_in)
        return await crud_student.get(db, obj.person_id)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
    except Exception as e:
        log.exception(e)
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{person_id}', response_model=StudentRead)
async def update_student(person_id: int, student_in: StudentUpdate, db: Session):
    obj = await crud_student.get(db, person_id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Студент не найден")
    try:
        return await crud_student.update(db, db_obj=obj, obj_in=student_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{person_id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_student(person_id: int, db: Session):
    try:
        await crud_student.remove(db, id=person_id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
