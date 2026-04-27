from typing import TYPE_CHECKING

from sqlalchemy import CheckConstraint, ForeignKey
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base


if TYPE_CHECKING:
    from .project import Project
    from .student import Student


class StudentSubject(Base):
    __tablename__ = "student_subject"

    student_id: Mapped[int] = mapped_column(
        ForeignKey("student.person_id", ondelete="CASCADE"), primary_key=True, nullable=False
    )
    subject_id: Mapped[int] = mapped_column(
        ForeignKey("subject.id", ondelete="CASCADE"), primary_key=True, nullable=False
    )


class TeacherSubject(Base):
    __tablename__ = "teacher_subject"

    teacher_id: Mapped[int] = mapped_column(
        ForeignKey("teacher.person_id", ondelete="CASCADE"), primary_key=True, nullable=False
    )
    subject_id: Mapped[int] = mapped_column(
        ForeignKey("subject.id", ondelete="CASCADE"), primary_key=True, nullable=False
    )


class ProjectStudent(Base):
    __tablename__ = "project_student"
    __table_args__ = (CheckConstraint("grade >= 0 AND grade <= 100", name="grade_range"),)

    project_id: Mapped[int] = mapped_column(
        ForeignKey("project.id", ondelete="CASCADE"), primary_key=True, nullable=False
    )
    student_id: Mapped[int] = mapped_column(
        ForeignKey("student.person_id", ondelete="CASCADE"), primary_key=True, nullable=False
    )
    grade: Mapped[int | None] = mapped_column(nullable=True)

    project: Mapped["Project"] = relationship(back_populates="project_students")
    student: Mapped["Student"] = relationship(back_populates="project_students")
