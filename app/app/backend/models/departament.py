from typing import TYPE_CHECKING

from sqlalchemy import ForeignKey, String, UniqueConstraint
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base
from .mixins import PkMixin


if TYPE_CHECKING:
    from .teacher import Teacher


class Departament(PkMixin, Base):
    __tablename__ = "departament"
    __table_args__ = (UniqueConstraint("name", "university_id"),)

    name: Mapped[str] = mapped_column(String(128), nullable=False)
    university_id: Mapped[int] = mapped_column(
        ForeignKey("university.id", ondelete="CASCADE"), nullable=False
    )

    teachers: Mapped[list["Teacher"]] = relationship(back_populates="departament", passive_deletes=True)
