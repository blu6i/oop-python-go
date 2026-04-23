from datetime import datetime
from pydantic import BaseModel, ConfigDict

from app.backend.schemes.person import PersonBase


class StudentBase(PersonBase):
    study_group_id: int


class StudentCreate(StudentBase):
    pass


class StudentUpdate(BaseModel):
    last_name: str | None = None
    first_name: str | None = None
    middle_name: str | None = None
    university_id: int | None = None
    study_group_id: int | None = None


class StudentRead(StudentBase):
    id: int
    added_at: datetime

    model_config = ConfigDict(from_attributes=True)
