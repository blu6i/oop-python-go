from .base import (
    CRUDBase,
    DatabaseError,
    IntegrityDatabaseError,
    NotFoundError,
)
from .university import university
from .departament import departament
from .study_group import study_group
from .subject import subject
from .person import person
from .student import student
from .teacher import teacher
from .project import project
from .associations import associations


__all__ = [
    "CRUDBase",
    "DatabaseError",
    "IntegrityDatabaseError",
    "NotFoundError",
    "university",
    "departament",
    "study_group",
    "subject",
    "person",
    "student",
    "teacher",
    "project",
    "associations",
]
