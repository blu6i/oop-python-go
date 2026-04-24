from fastapi import APIRouter

from app.backend.api.v1.universities import router as universities_router
from app.backend.api.v1.departaments import router as departaments_router
from app.backend.api.v1.study_groups import router as study_groups_router
from app.backend.api.v1.subjects import router as subjects_router
from app.backend.api.v1.persons import router as persons_router
from app.backend.api.v1.students import router as students_router
from app.backend.api.v1.teachers import router as teachers_router
from app.backend.api.v1.projects import router as projects_router
from app.backend.api.v1.associations import router as associations_router

api_router = APIRouter(prefix="/api/v1")

# Подключаем роутеры всех категорий
api_router.include_router(universities_router)
api_router.include_router(departaments_router)
api_router.include_router(study_groups_router)
api_router.include_router(subjects_router)
api_router.include_router(persons_router)
api_router.include_router(students_router)
api_router.include_router(teachers_router)
api_router.include_router(projects_router)
api_router.include_router(associations_router)