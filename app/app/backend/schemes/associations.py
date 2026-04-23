from pydantic import BaseModel, ConfigDict


class ProjectStudentBase(BaseModel):
    project_id: int
    student_id: int
    grade: int | None = None


class ProjectStudentCreate(ProjectStudentBase):
    pass


class ProjectStudentUpdate(BaseModel):
    grade: int | None = None


class ProjectStudentRead(ProjectStudentBase):
    model_config = ConfigDict(from_attributes=True)
