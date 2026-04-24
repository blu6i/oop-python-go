from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.project import project as crud_project
from app.backend.schemes.project import ProjectCreate, ProjectRead, ProjectUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/projects',
    tags=['projects']
)

@router.get('/{id}', response_model=ProjectRead)
async def get_project(id: int, db: Session):
    obj = await crud_project.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Project not found")
    return obj

@router.get('/', response_model=list[ProjectRead])
async def get_projects(db: Session, skip: int = 0, limit: int = 100):
    return await crud_project.get_all(db, skip=skip, limit=limit)

@router.post('/', response_model=ProjectRead, status_code=status.HTTP_201_CREATED)
async def create_project(project_in: ProjectCreate, db: Session):
    try:
        return await crud_project.create(db, obj_in=project_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{id}', response_model=ProjectRead)
async def update_project(id: int, project_in: ProjectUpdate, db: Session):
    obj = await crud_project.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Project not found")
    try:
        return await crud_project.update(db, db_obj=obj, obj_in=project_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_project(id: int, db: Session):
    try:
        await crud_project.remove(db, id=id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
