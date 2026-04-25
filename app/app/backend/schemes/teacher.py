from datetime import datetime
from pydantic import BaseModel, ConfigDict

from app.backend.schemes.person import PersonBase
from app.backend.schemes.subject import SubjectRead


class TeacherBase(PersonBase):
    departament_id: int


class TeacherCreate(TeacherBase):
    pass


class TeacherUpdate(BaseModel):
    last_name: str | None = None
    first_name: str | None = None
    middle_name: str | None = None
    university_id: int | None = None
    departament_id: int | None = None


class TeacherRead(TeacherBase):
    id: int
    added_at: datetime
    subjects: list[SubjectRead] = []

    model_config = ConfigDict(from_attributes=True)
