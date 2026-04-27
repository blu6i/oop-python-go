from typing import TYPE_CHECKING

from sqlalchemy import ForeignKey, String
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base
from .mixins import PkMixin, TimestampMixin


if TYPE_CHECKING:
    from .university import University
    from .subject import Subject


class Person(PkMixin, TimestampMixin, Base):
    __tablename__ = "person"

    last_name: Mapped[str] = mapped_column(String(48), nullable=False)
    first_name: Mapped[str] = mapped_column(String(48), nullable=False)
    middle_name: Mapped[str | None] = mapped_column(String(64), nullable=True)
    university_id: Mapped[int] = mapped_column(
        ForeignKey("university.id", ondelete="CASCADE"), nullable=False
    )

    university: Mapped["University"] = relationship(back_populates="people")
