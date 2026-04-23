from app.backend.models.subject import Subject
from app.backend.schemes.subject import SubjectCreate, SubjectUpdate
from app.backend.crud.base import CRUDBase


class CRUDSubject(CRUDBase[Subject, SubjectCreate, SubjectUpdate]):
    pass


subject = CRUDSubject(Subject)
