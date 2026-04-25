from datetime import datetime
from pydantic import BaseModel, ConfigDict

from app.backend.schemes.person import PersonBase
from app.backend.schemes.subject import SubjectRead


class StudentBase(PersonBase):
    group_id: int


class StudentCreate(StudentBase):
    pass


class StudentUpdate(BaseModel):
    last_name: str | None = None
    first_name: str | None = None
    middle_name: str | None = None
    university_id: int | None = None
    group_id: int | None = None


class StudentRead(StudentBase):
    id: int
    added_at: datetime
    subjects: list[SubjectRead] = []

    model_config = ConfigDict(from_attributes=True)
