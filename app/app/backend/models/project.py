import enum
from datetime import date, datetime
from typing import TYPE_CHECKING

from sqlalchemy import Enum, ForeignKey, String, func
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base
from .mixins import PkMixin


if TYPE_CHECKING:
    from .teacher import Teacher
    from .student import Student
    from .associations import ProjectStudent


class ProjectStatus(enum.Enum):
    PLANNING = "planning"
    IN_PROGRESS = "in_progress"
    COMPLETED = "completed"
    CANCELLED = "cancelled"


class Project(PkMixin, Base):
    __tablename__ = "project"

    title: Mapped[str] = mapped_column(String(64), nullable=False)
    description: Mapped[str | None] = mapped_column(String(256), nullable=True)
    owner_id: Mapped[int] = mapped_column(ForeignKey("teacher.person_id"), nullable=False)
    status: Mapped[ProjectStatus] = mapped_column(
        Enum(ProjectStatus), nullable=False, default=ProjectStatus.PLANNING
    )

    owner: Mapped["Teacher"] = relationship(back_populates="projects")
    project_students: Mapped[list["ProjectStudent"]] = relationship(
        back_populates="project"
    )
    created_at: Mapped[datetime] = mapped_column(
        nullable=False, server_default=func.now()
    )
    deadline: Mapped[date | None] = mapped_column(nullable=True)
