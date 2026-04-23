from typing import TYPE_CHECKING

from sqlalchemy import String
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base
from .mixins import PkMixin


if TYPE_CHECKING:
    from .student import Student
    from .teacher import Teacher


class Subject(PkMixin, Base):
    __tablename__ = "subject"

    name: Mapped[str] = mapped_column(String(128), unique=True, nullable=False)

    students: Mapped[list["Student"]] = relationship(
        secondary="student_subject", back_populates="subjects"
    )
    teachers: Mapped[list["Teacher"]] = relationship(
        secondary="teacher_subject", back_populates="subjects"
    )
