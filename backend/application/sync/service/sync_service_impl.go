package syncservice

import (
	"fmt"
	"golang-wails-reactjs/backend/domain/auth"
	"golang-wails-reactjs/backend/domain/student"
	"golang-wails-reactjs/backend/domain/sync"
	"time"
)

type service struct {
	repo        sync.Repository
	studentRepo student.Repository
	authRepo    auth.Repository
}

func New(r sync.Repository, s student.Repository, a auth.Repository) sync.Service {
	return &service{
		repo:        r,
		studentRepo: s,
		authRepo:    a,
	}
}

func (s *service) GetDatas() (*[]sync.Sync, error) {
	return s.repo.GetSyncs()
}

func (s *service) GetData(id int) (*sync.Sync, error) {
	return s.repo.GetSync(id)
}

func (s *service) SyncUploadData(email string) error {
	result, _ := s.repo.GetSyncByStatus("running")
	if result.ID != 0 {
		return fmt.Errorf("sync already running")
	}
	user, err := s.authRepo.FindByEmail(email)
	if err != nil {
		return err
	}

	payload := &sync.Sync{
		CreatedBy: user.Code,
		CreatedAt: time.Now().UnixMilli(),
		StartDate: time.Now().UnixMilli(),
		SyncType:  "upload",
		Status:    "running",
	}

	lastId, err := s.repo.CreateSync(payload)
	if err != nil {
		return err
	}

	//sync upload data
	go s.UploadData(lastId)
	return nil
}

func (s *service) SyncDownloadData(email string) error {
	result, _ := s.repo.GetSyncByStatus("running")
	if result.ID != 0 {
		return fmt.Errorf("sync already running")
	}

	user, err := s.authRepo.FindByEmail(email)
	if err != nil {
		return err
	}

	payload := &sync.Sync{
		CreatedBy: user.Code,
		CreatedAt: time.Now().UnixMilli(),
		StartDate: time.Now().UnixMilli(),
		SyncType:  "download",
		Status:    "running",
	}

	lastId, err := s.repo.CreateSync(payload)
	if err != nil {
		return err
	}

	//sync download data
	go s.DownloadData(lastId, user.Code)
	return nil
}

func (s *service) UploadData(syncId int64) {
	message := "success"
	message = s.uploadStudent("data_siswa", syncId)

	s.repo.UpdateSync(&sync.Sync{
		Status:  "finished",
		Message: message,
		EndDate: time.Now().UnixMilli(),
		ID:      int(syncId),
	})
}

func (s *service) GetDataDetails(id int) (*[]sync.SyncLogs, error) {
	return s.repo.GetSyncLogs(id)
}

func (s *service) DownloadData(syncId int64, userId string) {
	message := "success"
	message = s.downloadStudent("data_siswa", userId, syncId)

	s.repo.UpdateSync(&sync.Sync{
		Status:  "finished",
		Message: message,
		EndDate: time.Now().UnixMilli(),
		ID:      int(syncId),
	})
}
