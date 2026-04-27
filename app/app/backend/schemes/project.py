from app.backend.enums import ProjectStatus
from datetime import date, datetime
from pydantic import BaseModel, ConfigDict, Field


class ProjectBase(BaseModel):
    title: str = Field(..., min_length=1)
    description: str | None = None
    owner_id: int
    status: ProjectStatus = ProjectStatus.PLANNING
    deadline: date | None = None

    model_config = ConfigDict(str_strip_whitespace=True)


class ProjectCreate(ProjectBase):
    pass


class ProjectUpdate(BaseModel):
    title: str | None = None
    description: str | None = None
    owner_id: int | None = None
    status: ProjectStatus | None = None
    deadline: date | None = None


class ProjectRead(ProjectBase):
    id: int
    created_at: datetime

    model_config = ConfigDict(from_attributes=True)
