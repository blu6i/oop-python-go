from pydantic import BaseModel, ConfigDict


class UniversityBase(BaseModel):
    name: str


class UniversityCreate(UniversityBase):
    pass


class UniversityUpdate(BaseModel):
    name: str | None = None


class UniversityRead(UniversityBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
