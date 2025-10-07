package syncservice

import (
	"fmt"
	"golang-wails-reactjs/backend/domain/student"
	"golang-wails-reactjs/backend/domain/sync"
	"golang-wails-reactjs/backend/utils"

	"strings"
)

func (s *service) uploadStudent(sheetName string, syncId int64) string {
	result, err := s.studentRepo.GetStudentsBySync()
	if err != nil {
		return err.Error()
	}

	//sync data
	successCount := 0
	failedCount := 0
	message := "-"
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
			message += err.Error()
			failedCount++
		} else {
			successCount++
		}

		//update synced
		err = s.studentRepo.UpdateStudentSynced(student.ID)
		if err != nil {
			return err.Error()
		}
	}

	err = s.repo.CreateSyncLogs(&sync.SyncLogs{
		SessionId:   syncId,
		TableName:   sheetName,
		SuccessData: successCount,
		FailedData:  failedCount,
		Message:     message,
	})
	if err != nil {
		return err.Error()
	}
	return "success"
}

func (s *service) downloadStudent(sheetName, userId string, syncId int64) string {
	result, err := s.repo.GetGoogleSheet(sheetName, userId)
	if err != nil {
		return err.Error()
	}
	successCount := 0
	failedCount := 0
	message := "-"
	for _, row := range result {
		ttl := strings.Split(row[3].(string), ", ")
		tempat := ""
		tanggal := ""
		if len(ttl) > 1 {
			tempat = ttl[0]
			tanggal = ttl[1]
		}

		student := student.Student{
			Nis:          utils.ConvertToString(row[0]),
			Name:         utils.ConvertToString(row[1]),
			Gender:       utils.ConvertToString(row[2]),
			TempatLahir:  tempat,
			TanggalLahir: tanggal,
			Kelas:        utils.ConvertToString(row[4]),
			Angkatan:     utils.ConvertToString(row[5]),
			Alamat:       utils.ConvertToString(row[6]),
			NamaAyah:     utils.ConvertToString(row[7]),
			NamaIbu:      utils.ConvertToString(row[8]),
			Phone:        utils.ConvertToString(row[9]),
			Email:        utils.ConvertToString(row[10]),
			Status:       utils.ConvertToString(row[11]),
			Key:          utils.ConvertToString(row[12]),
			CreatedBy:    utils.ConvertToString(row[13]),
			Synced:       true,
		}
		err = s.studentRepo.CreateOrUpdateStudent(&student)
		if err != nil {
			message += err.Error()
			failedCount++
		} else {
			successCount++
		}
	}
	err = s.repo.CreateSyncLogs(&sync.SyncLogs{
		SessionId:   syncId,
		TableName:   sheetName,
		SuccessData: successCount,
		FailedData:  failedCount,
		Message:     message,
	})
	if err != nil {
		return err.Error()
	}
	return "success"
}
