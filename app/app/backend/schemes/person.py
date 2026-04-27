from datetime import datetime
from pydantic import BaseModel, ConfigDict, Field


class PersonBase(BaseModel):
    last_name: str = Field(..., min_length=1)
    first_name: str = Field(..., min_length=1)
    middle_name: str | None = None
    university_id: int

    model_config = ConfigDict(str_strip_whitespace=True)


class PersonCreate(PersonBase):
    pass


class PersonUpdate(BaseModel):
    last_name: str | None = None
    first_name: str | None = None
    middle_name: str | None = None
    university_id: int | None = None


class PersonRead(PersonBase):
    id: int
    added_at: datetime

    model_config = ConfigDict(from_attributes=True)
