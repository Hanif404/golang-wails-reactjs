package syncservice

import (
	"fmt"
	"golang-wails-reactjs/backend/domain/student"
	"golang-wails-reactjs/backend/domain/sync"
)

func (s *service) uploadStudent(sheetName string, syncId int64) string {
	result, err := s.studentRepo.GetStudentsBySync()
	if err != nil {
		return err.Error()
	}

	//sync data
	for _, student := range *result {
		//send to sheet
		ttl := fmt.Sprintf("%s, %s", student.TempatLahir, student.TanggalLahir)
		message := "-"
		err = s.repo.PostGoogleSheet(sheetName, sync.SyncStudent{
			Nis:       student.Nis,
			Name:      student.Name,
			Gender:    student.Gender,
			Ttl:       ttl,
			Kelas:     student.Kelas,
			Angkatan:  student.Angkatan,
			Alamat:    student.Alamat,
			NamaAyah:  student.NamaAyah,
			NamaIbu:   student.NamaIbu,
			Phone:     student.Phone,
			Email:     student.Email,
			Status:    student.Status,
			Key:       student.Key,
			CreatedBy: student.CreatedBy,
		})
		if err != nil {
			message = err.Error()
		}
		status := "success"
		if message != "-" {
			status = "failed"
		}

		err = s.repo.CreateSyncLogs(&sync.SyncLogs{
			SessionId: syncId,
			TableName: sheetName,
			RecordId:  student.Key,
			Message:   message,
			Status:    status,
		})
		if err != nil {
			return err.Error()
		}

		//update synced
		err = s.studentRepo.UpdateStudentSynced(student.ID)
		if err != nil {
			return err.Error()
		}
	}
	return "success"
}

func (s *service) downloadStudent(sheetName, userId string, syncId int64) string {
	var students []student.Student
	var result interface{} = &students
	err := s.repo.GetGoogleSheet(sheetName, userId, &result)
	if err != nil {
		return err.Error()
	}

	// for _, student := range students {
	// 	message := "-"
	// 	err = s.studentRepo.CreateOrUpdateStudent(&student)
	// 	if err != nil {
	// 		message = err.Error()
	// 	}
	// 	status := "success"
	// 	if message != "-" {
	// 		status = "failed"
	// 	}

	// 	err = s.repo.CreateSyncLogs(&sync.SyncLogs{
	// 		SessionId: syncId,
	// 		TableName: sheetName,
	// 		RecordId:  student.Key,
	// 		Message:   message,
	// 		Status:    status,
	// 	})
	// 	if err != nil {
	// 		return err.Error()
	// 	}
	// }

	return "success"
}
