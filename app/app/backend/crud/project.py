from app.backend.models.project import Project
from app.backend.schemes.project import ProjectCreate, ProjectUpdate
from app.backend.crud.base import CRUDBase


class CRUDProject(CRUDBase[Project, ProjectCreate, ProjectUpdate]):
    pass


project = CRUDProject(Project)
