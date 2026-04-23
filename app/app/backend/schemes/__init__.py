from .university import (
    UniversityBase,
    UniversityCreate,
    UniversityUpdate,
    UniversityRead,
)
from .subject import (
    SubjectBase,
    SubjectCreate,
    SubjectUpdate,
    SubjectRead,
)
from .departament import (
    DepartamentBase,
    DepartamentCreate,
    DepartamentUpdate,
    DepartamentRead,
)
from .study_group import (
    StudyGroupBase,
    StudyGroupCreate,
    StudyGroupUpdate,
    StudyGroupRead,
)
from .person import (
    PersonBase,
    PersonCreate,
    PersonUpdate,
    PersonRead,
)
from .student import (
    StudentBase,
    StudentCreate,
    StudentUpdate,
    StudentRead,
)
from .teacher import (
    TeacherBase,
    TeacherCreate,
    TeacherUpdate,
    TeacherRead,
)
from .project import (
    ProjectStatus,
    ProjectBase,
    ProjectCreate,
    ProjectUpdate,
    ProjectRead,
)
from .associations import (
    ProjectStudentBase,
    ProjectStudentCreate,
    ProjectStudentUpdate,
    ProjectStudentRead,
)

__all__ = [
    "UniversityBase", "UniversityCreate", "UniversityUpdate", "UniversityRead",
    "SubjectBase", "SubjectCreate", "SubjectUpdate", "SubjectRead",
    "DepartamentBase", "DepartamentCreate", "DepartamentUpdate", "DepartamentRead",
    "StudyGroupBase", "StudyGroupCreate", "StudyGroupUpdate", "StudyGroupRead",
    "PersonBase", "PersonCreate", "PersonUpdate", "PersonRead",
    "StudentBase", "StudentCreate", "StudentUpdate", "StudentRead",
    "TeacherBase", "TeacherCreate", "TeacherUpdate", "TeacherRead",
    "ProjectStatus", "ProjectBase", "ProjectCreate", "ProjectUpdate", "ProjectRead",
    "ProjectStudentBase", "ProjectStudentCreate", "ProjectStudentUpdate", "ProjectStudentRead",
]
