from pydantic import BaseModel, ConfigDict, Field


class DepartamentBase(BaseModel):
    name: str = Field(..., min_length=1)
    university_id: int

    model_config = ConfigDict(str_strip_whitespace=True)


class DepartamentCreate(DepartamentBase):
    pass


class DepartamentUpdate(BaseModel):
    name: str | None = None
    university_id: int | None = None


class DepartamentRead(DepartamentBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
