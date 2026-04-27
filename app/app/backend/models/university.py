from typing import TYPE_CHECKING

from sqlalchemy import String
from sqlalchemy.orm import Mapped, mapped_column, relationship

from .base import Base
from .mixins import PkMixin


if TYPE_CHECKING:
    from .person import Person


class University(PkMixin, Base):
    __tablename__ = "university"

    name: Mapped[str] = mapped_column(String(128), unique=True, nullable=False)

    people: Mapped[list["Person"]] = relationship(back_populates="university", passive_deletes=True)
