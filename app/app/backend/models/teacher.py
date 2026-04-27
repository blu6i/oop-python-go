from typing import TYPE_CHECKING

from sqlalchemy import ForeignKey
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .person import Person


if TYPE_CHECKING:
    from .subject import Subject
    from .departament import Departament
    from .project import Project


class Teacher(Person):
    __tablename__ = "teacher"

    person_id: Mapped[int] = mapped_column(
        ForeignKey("person.id", ondelete="CASCADE"), primary_key=True, nullable=False
    )
    departament_id: Mapped[int] = mapped_column(
        ForeignKey("departament.id"), nullable=False
    )

    departament: Mapped["Departament"] = relationship(back_populates="teachers")
    subjects: Mapped[list["Subject"]] = relationship(
        secondary="teacher_subject", back_populates="teachers"
    )
    projects: Mapped[list["Project"]] = relationship(back_populates="owner", passive_deletes=True)
