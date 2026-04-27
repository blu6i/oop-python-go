from pydantic import BaseModel, ConfigDict, Field


class StudyGroupBase(BaseModel):
    name: str = Field(..., min_length=1)
    university_id: int

    model_config = ConfigDict(str_strip_whitespace=True)


class StudyGroupCreate(StudyGroupBase):
    pass


class StudyGroupUpdate(BaseModel):
    name: str | None = None
    university_id: int | None = None


class StudyGroupRead(StudyGroupBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
