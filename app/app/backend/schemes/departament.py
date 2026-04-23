from pydantic import BaseModel, ConfigDict


class DepartamentBase(BaseModel):
    name: str
    university_id: int


class DepartamentCreate(DepartamentBase):
    pass


class DepartamentUpdate(BaseModel):
    name: str | None = None
    university_id: int | None = None


class DepartamentRead(DepartamentBase):
    id: int

    model_config = ConfigDict(from_attributes=True)
