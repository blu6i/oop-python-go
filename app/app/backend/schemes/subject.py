from pydantic import BaseModel, ConfigDict, Field


class SubjectBase(BaseModel):
    name: str = Field(..., min_length=1)

    model_config = ConfigDict(str_strip_whitespace=True)


class SubjectCreate(SubjectBase):
    pass


class SubjectUpdate(BaseModel):
    name: str | None = None


class SubjectRead(SubjectBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
