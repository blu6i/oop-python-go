from app.backend.models.university import University
from app.backend.schemes.university import UniversityCreate, UniversityUpdate
from app.backend.crud.base import CRUDBase


class CRUDUniversity(CRUDBase[University, UniversityCreate, UniversityUpdate]):
    pass


university = CRUDUniversity(University)
