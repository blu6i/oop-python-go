from pydantic import BaseModel, ConfigDict


class StudyGroupBase(BaseModel):
    name: str
    university_id: int


class StudyGroupCreate(StudyGroupBase):
    pass


class StudyGroupUpdate(BaseModel):
    name: str | None = None
    university_id: int | None = None


class StudyGroupRead(StudyGroupBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
