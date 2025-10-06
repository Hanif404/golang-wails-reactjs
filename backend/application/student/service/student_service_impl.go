package studentservice

import (
	domainAuth "golang-wails-reactjs/backend/domain/auth"
	"golang-wails-reactjs/backend/domain/student"
	"time"

	"github.com/google/uuid"
)

type service struct {
	repo     student.Repository
	repoAuth domainAuth.Repository
}

func New(r student.Repository, ra domainAuth.Repository) student.Service {
	return &service{
		repo:     r,
		repoAuth: ra,
	}
}

func (s *service) GetStudents() (*[]student.Student, error) {
	return s.repo.GetStudents()
}

func (s *service) GetStudent(id int) (*student.Student, error) {
	return s.repo.GetStudent(id)
}

func (s *service) SaveData(student *student.Student) error {
	user, err := s.repoAuth.FindSessionlatest()
	if err != nil {
		return err
	}

	if student.ID == 0 {
		student.CreatedAt = time.Now().UnixMilli()
		student.Key = uuid.New().String()
		student.CreatedBy = user.Code

		return s.repo.CreateStudent(student)
	}
	return s.repo.UpdateStudent(student)
}

func (s *service) DeleteData(id int) error {
	return s.repo.DeleteStudent(id)
}
