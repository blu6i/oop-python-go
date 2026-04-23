from .base import Base
from .university import University
from .subject import Subject
from .departament import Departament
from .study_group import StudyGroup
from .person import Person
from .student import Student
from .teacher import Teacher
from .project import Project, ProjectStatus
from .associations import StudentSubject, TeacherSubject, ProjectStudent

__all__ = [
    "Base",
    "University",
    "Subject",
    "Departament",
    "StudyGroup",
    "Person",
    "Student",
    "Teacher",
    "Project",
    "ProjectStatus",
    "StudentSubject",
    "TeacherSubject",
    "ProjectStudent",
]