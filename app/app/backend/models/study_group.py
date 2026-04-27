from typing import TYPE_CHECKING

from sqlalchemy import ForeignKey, String, UniqueConstraint
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base
from .mixins import PkMixin


if TYPE_CHECKING:
    from .student import Student


class StudyGroup(PkMixin, Base):
    __tablename__ = "study_group"
    __table_args__ = (UniqueConstraint("name", "university_id"),)

    name: Mapped[str] = mapped_column(String(64), nullable=False)
    university_id: Mapped[int] = mapped_column(
        ForeignKey("university.id", ondelete="CASCADE"), nullable=False
    )

    students: Mapped[list["Student"]] = relationship(back_populates="study_group", passive_deletes=True)
