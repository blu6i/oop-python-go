from typing import List, Optional
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.exc import IntegrityError, SQLAlchemyError

from app.backend.models.associations import ProjectStudent, StudentSubject, TeacherSubject
from app.backend.schemes.associations import ProjectStudentCreate, ProjectStudentUpdate
from app.backend.crud.base import DatabaseError, IntegrityDatabaseError, NotFoundError


class CRUDAssociations:
    # Project ↔ Student (Association Object)
    async def get_project_students(self, db: AsyncSession) -> List[ProjectStudent]:
        result = await db.execute(select(ProjectStudent))
        return list(result.scalars().all())

    async def get_project_student(self, db: AsyncSession, project_id: int, student_id: int) -> Optional[ProjectStudent]:
        result = await db.execute(
            select(ProjectStudent)
            .where(ProjectStudent.project_id == project_id, ProjectStudent.student_id == student_id)
        )
        return result.scalar_one_or_none()

    async def add_project_student(self, db: AsyncSession, obj_in: ProjectStudentCreate) -> ProjectStudent:
        db_obj = ProjectStudent(**obj_in.model_dump())
        db.add(db_obj)
        try:
            await db.commit()
            await db.refresh(db_obj)
            return db_obj
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Integrity error adding student to project: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error adding student to project: {str(e)}")

    async def update_project_student(
        self, db: AsyncSession, project_id: int, student_id: int, obj_in: ProjectStudentUpdate
    ) -> ProjectStudent:
        db_obj = await self.get_project_student(db, project_id, student_id)
        if not db_obj:
            raise NotFoundError(f"ProjectStudent link not found")
        
        update_data = obj_in.model_dump(exclude_unset=True)
        for field, value in update_data.items():
            setattr(db_obj, field, value)
            
        db.add(db_obj)
        try:
            await db.commit()
            await db.refresh(db_obj)
            return db_obj
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Integrity error updating project student: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error updating project student: {str(e)}")

    async def remove_project_student(self, db: AsyncSession, project_id: int, student_id: int) -> None:
        db_obj = await self.get_project_student(db, project_id, student_id)
        if not db_obj:
            raise NotFoundError(f"ProjectStudent link not found")
        try:
            await db.delete(db_obj)
            await db.commit()
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error removing student from project: {str(e)}")

    # Subject ↔ Student (Many-to-Many secondary)
    async def get_student_subjects(self, db: AsyncSession) -> List[StudentSubject]:
        result = await db.execute(select(StudentSubject))
        return list(result.scalars().all())

    async def add_student_subject(self, db: AsyncSession, student_id: int, subject_id: int) -> None:
        db_obj = StudentSubject(student_id=student_id, subject_id=subject_id)
        db.add(db_obj)
        try:
            await db.commit()
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Integrity error adding subject to student: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error adding subject to student: {str(e)}")

    async def remove_student_subject(self, db: AsyncSession, student_id: int, subject_id: int) -> None:
        result = await db.execute(
            select(StudentSubject).where(
                StudentSubject.student_id == student_id, StudentSubject.subject_id == subject_id
            )
        )
        db_obj = result.scalar_one_or_none()
        if not db_obj:
            raise NotFoundError("StudentSubject link not found")
        try:
            await db.delete(db_obj)
            await db.commit()
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error removing subject from student: {str(e)}")

    # Subject ↔ Teacher (Many-to-Many secondary)
    async def get_teacher_subjects(self, db: AsyncSession) -> List[TeacherSubject]:
        result = await db.execute(select(TeacherSubject))
        return list(result.scalars().all())

    async def add_teacher_subject(self, db: AsyncSession, teacher_id: int, subject_id: int) -> None:
        db_obj = TeacherSubject(teacher_id=teacher_id, subject_id=subject_id)
        db.add(db_obj)
        try:
            await db.commit()
        except IntegrityError as e:
            await db.rollback()
            raise IntegrityDatabaseError(f"Integrity error adding subject to teacher: {str(e)}")
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error adding subject to teacher: {str(e)}")

    async def remove_teacher_subject(self, db: AsyncSession, teacher_id: int, subject_id: int) -> None:
        result = await db.execute(
            select(TeacherSubject).where(
                TeacherSubject.teacher_id == teacher_id, TeacherSubject.subject_id == subject_id
            )
        )
        db_obj = result.scalar_one_or_none()
        if not db_obj:
            raise NotFoundError("TeacherSubject link not found")
        try:
            await db.delete(db_obj)
            await db.commit()
        except SQLAlchemyError as e:
            await db.rollback()
            raise DatabaseError(f"Database error removing subject from teacher: {str(e)}")


associations = CRUDAssociations()
