from typing import Any, List, Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession
from pydantic import BaseModel

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.associations import associations as crud_associations
from app.backend.schemes.associations import ProjectStudentCreate, ProjectStudentRead, ProjectStudentUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/associations',
    tags=['associations']
)

# --- Project  Student ---

@router.get('/project-student', response_model=List[ProjectStudentRead])
async def get_project_students(db: Session):
    return await crud_associations.get_project_students(db)

@router.post('/project-student', response_model=ProjectStudentRead, status_code=status.HTTP_201_CREATED)
async def create_project_student(obj_in: ProjectStudentCreate, db: Session):
    try:
        return await crud_associations.add_project_student(db, obj_in=obj_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/project-student', response_model=ProjectStudentRead)
async def update_project_student(project_id: int, student_id: int, obj_in: ProjectStudentUpdate, db: Session):
    try:
        return await crud_associations.update_project_student(db, project_id, student_id, obj_in)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/project-student', status_code=status.HTTP_204_NO_CONTENT)
async def delete_project_student(project_id: int, student_id: int, db: Session):
    try:
        await crud_associations.remove_project_student(db, project_id, student_id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

# --- Subject  Student ---
class StudentSubjectInput(BaseModel):
    student_id: int
    subject_id: int

@router.get('/student-subject', response_model=List[Any])
async def get_student_subjects(db: Session):
    return await crud_associations.get_student_subjects(db)

@router.post('/student-subject', status_code=status.HTTP_201_CREATED)
async def create_student_subject(obj_in: StudentSubjectInput, db: Session):
    try:
        await crud_associations.add_student_subject(db, obj_in.student_id, obj_in.subject_id)
        return {"status": "success"}
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/student-subject', status_code=status.HTTP_204_NO_CONTENT)
async def delete_student_subject(student_id: int, subject_id: int, db: Session):
    try:
        await crud_associations.remove_student_subject(db, student_id, subject_id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

# --- Subject  Teacher ---
class TeacherSubjectInput(BaseModel):
    teacher_id: int
    subject_id: int

@router.get('/teacher-subject', response_model=List[Any])
async def get_teacher_subjects(db: Session):
    return await crud_associations.get_teacher_subjects(db)

@router.post('/teacher-subject', status_code=status.HTTP_201_CREATED)
async def create_teacher_subject(obj_in: TeacherSubjectInput, db: Session):
    try:
        await crud_associations.add_teacher_subject(db, obj_in.teacher_id, obj_in.subject_id)
        return {"status": "success"}
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/teacher-subject', status_code=status.HTTP_204_NO_CONTENT)
async def delete_teacher_subject(teacher_id: int, subject_id: int, db: Session):
    try:
        await crud_associations.remove_teacher_subject(db, teacher_id, subject_id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
