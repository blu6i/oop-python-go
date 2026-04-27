from typing import TYPE_CHECKING

from sqlalchemy import ForeignKey
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .person import Person


if TYPE_CHECKING:
    from .subject import Subject
    from .project import Project
    from .study_group import StudyGroup
    from .associations import ProjectStudent


class Student(Person):
    __tablename__ = "student"

    person_id: Mapped[int] = mapped_column(
        ForeignKey("person.id", ondelete="CASCADE"), primary_key=True, nullable=False
    )
    group_id: Mapped[int] = mapped_column(
        ForeignKey("study_group.id"), nullable=False
    )

    study_group: Mapped["StudyGroup"] = relationship(back_populates="students")
    subjects: Mapped[list["Subject"]] = relationship(
        secondary="student_subject", back_populates="students"
    )
    project_students: Mapped[list["ProjectStudent"]] = relationship(
        back_populates="student"
    )
