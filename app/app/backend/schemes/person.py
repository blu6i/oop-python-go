from datetime import datetime
from pydantic import BaseModel, ConfigDict


class PersonBase(BaseModel):
    last_name: str
    first_name: str
    middle_name: str | None = None
    university_id: int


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
