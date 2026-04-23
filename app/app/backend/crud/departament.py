from app.backend.models.departament import Departament
from app.backend.schemes.departament import DepartamentCreate, DepartamentUpdate
from app.backend.crud.base import CRUDBase


class CRUDDepartament(CRUDBase[Departament, DepartamentCreate, DepartamentUpdate]):
    pass


departament = CRUDDepartament(Departament)
