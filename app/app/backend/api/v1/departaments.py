from typing import Annotated
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.ext.asyncio import AsyncSession

from app.backend.core.database import async_db
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError
from app.backend.crud.departament import departament as crud_departament
from app.backend.schemes.departament import DepartamentCreate, DepartamentRead, DepartamentUpdate

Session = Annotated[AsyncSession, Depends(async_db.get_session)]

router = APIRouter(
    prefix='/departaments',
    tags=['departaments']
)

@router.get('/{id}', response_model=DepartamentRead)
async def get_departament(id: int, db: Session):
    obj = await crud_departament.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Departament not found")
    return obj

@router.get('/', response_model=list[DepartamentRead])
async def get_departaments(db: Session, skip: int = 0, limit: int = 100):
    return await crud_departament.get_all(db, skip=skip, limit=limit)

@router.post('/', response_model=DepartamentRead, status_code=status.HTTP_201_CREATED)
async def create_departament(dept_in: DepartamentCreate, db: Session):
    try:
        return await crud_departament.create(db, obj_in=dept_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.patch('/{id}', response_model=DepartamentRead)
async def update_departament(id: int, dept_in: DepartamentUpdate, db: Session):
    obj = await crud_departament.get(db, id)
    if not obj:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Departament not found")
    try:
        return await crud_departament.update(db, db_obj=obj, obj_in=dept_in)
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))

@router.delete('/{id}', status_code=status.HTTP_204_NO_CONTENT)
async def delete_departament(id: int, db: Session):
    try:
        await crud_departament.remove(db, id=id)
    except NotFoundError as e:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail=str(e))
    except IntegrityDatabaseError as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=str(e))
    except DatabaseError as e:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail=str(e))
