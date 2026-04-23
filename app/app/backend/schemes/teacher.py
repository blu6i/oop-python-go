from pydantic import BaseModel, ConfigDict


class TeacherBase(BaseModel):
    person_id: int
    departament_id: int


class TeacherCreate(TeacherBase):
    pass


class TeacherUpdate(BaseModel):
    person_id: int | None = None
    departament_id: int | None = None


class TeacherRead(TeacherBase):
    # person_id is the PK here
    model_config = ConfigDict(from_attributes=True)
