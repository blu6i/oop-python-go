from pydantic import BaseModel, ConfigDict, Field


class UniversityBase(BaseModel):
    name: str = Field(..., min_length=1)

    model_config = ConfigDict(str_strip_whitespace=True)


class UniversityCreate(UniversityBase):
    pass


class UniversityUpdate(BaseModel):
    name: str | None = None


class UniversityRead(UniversityBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
