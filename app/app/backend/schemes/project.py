from app.backend.enums import ProjectStatus
from datetime import date, datetime
from pydantic import BaseModel, ConfigDict


class ProjectBase(BaseModel):
    title: str
    description: str | None = None
    owner_id: int
    status: ProjectStatus = ProjectStatus.PLANNING
    deadline: date | None = None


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
