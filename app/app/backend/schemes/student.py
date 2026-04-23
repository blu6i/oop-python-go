from pydantic import BaseModel, ConfigDict


class StudentBase(BaseModel):
    person_id: int
    study_group_id: int


class StudentCreate(StudentBase):
    pass


class StudentUpdate(BaseModel):
    person_id: int | None = None
    study_group_id: int | None = None


class StudentRead(StudentBase):
    # person_id is the PK here
    model_config = ConfigDict(from_attributes=True)
