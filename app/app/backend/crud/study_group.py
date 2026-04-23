from app.backend.models.study_group import StudyGroup
from app.backend.schemes.study_group import StudyGroupCreate, StudyGroupUpdate
from app.backend.crud.base import CRUDBase


class CRUDStudyGroup(CRUDBase[StudyGroup, StudyGroupCreate, StudyGroupUpdate]):
    pass


study_group = CRUDStudyGroup(StudyGroup)
