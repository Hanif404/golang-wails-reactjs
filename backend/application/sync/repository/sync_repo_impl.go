package syncrepository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"golang-wails-reactjs/backend/domain/sync"
	"golang-wails-reactjs/backend/pkg/google"
	"time"
)

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) sync.Repository {
	return &repo{
		db,
	}
}

var spreadSheetId string = "AKfycbxaziHcZKf27eOpgk9BrTGWx6W7se7DCV0VMBgXdib46o_iN-D0YP8vig1g30a313wWIQ"

func (r *repo) GetSyncs() (*[]sync.Sync, error) {
	rows, err := r.db.Query("SELECT id, syncType, createdAt, createdBy, startDate, endDate, message, status FROM sync_sessions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var syncs []sync.Sync
	for rows.Next() {
		var s sync.Sync
		err := rows.Scan(&s.ID, &s.SyncType, &s.CreatedAt, &s.CreatedBy, &s.StartDate, &s.EndDate, &s.Message, &s.Status)
		if err != nil {
			return nil, err
		}
		syncs = append(syncs, s)
	}

	return &syncs, nil
}

func (r *repo) GetSync(id int) (*sync.Sync, error) {
	var s sync.Sync
	err := r.db.QueryRow("SELECT id, syncType, createdAt, createdBy, startDate, endDate, message, status FROM sync_sessions WHERE id = ?", id).Scan(&s.ID, &s.SyncType, &s.CreatedAt, &s.CreatedBy, &s.StartDate, &s.EndDate, &s.Message, &s.Status)
	if err != nil {
		return &sync.Sync{}, err
	}
	return &s, nil
}

func (r *repo) GetSyncByStatus(status string) (*sync.Sync, error) {
	var s sync.Sync
	err := r.db.QueryRow("SELECT id, syncType, createdAt, createdBy, startDate, endDate, message, status FROM sync_sessions WHERE status = ?", status).Scan(&s.ID, &s.SyncType, &s.CreatedAt, &s.CreatedBy, &s.StartDate, &s.EndDate, &s.Message, &s.Status)
	if err != nil {
		return &sync.Sync{}, err
	}
	return &s, nil
}

func (r *repo) CreateSync(s *sync.Sync) (int64, error) {
	result, err := r.db.Exec("INSERT INTO sync_sessions (syncType, createdAt, createdBy, startDate, endDate, message, status) VALUES (?, ?, ?, ?, ?, ?, ?)", s.SyncType, s.CreatedAt, s.CreatedBy, s.StartDate, s.EndDate, s.Message, s.Status)
	if err != nil {
		return 0, err
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return lastID, nil
}

func (r *repo) UpdateSync(s *sync.Sync) error {
	_, err := r.db.Exec("UPDATE sync_sessions SET endDate = ?, message = ?, status = ? WHERE id = ?", s.EndDate, s.Message, s.Status, s.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) PostGoogleSheet(sheet string, payload any) error {
	_, err := google.PostResponse(spreadSheetId, "?sheet="+sheet, payload)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) GetGoogleSheet(sheet, userId string) ([][]interface{}, error) {
	var syncResponse sync.SyncResponse
	result, err := google.GetResponse(spreadSheetId, "?sheet="+sheet+"&createdBy="+userId)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(result, &syncResponse)
	if err != nil {
		fmt.Printf("Error unmarshaling JSON: %v\n", err)
		return nil, err
	}
	return syncResponse.Data, nil
}

func (r *repo) CreateSyncLogs(s *sync.SyncLogs) error {
	_, err := r.db.Exec("INSERT INTO sync_logs (sessionId, tableName, successData, failedData, message, createdAt) VALUES (?, ?, ?, ?, ?, ?)", s.SessionId, s.TableName, s.SuccessData, s.FailedData, s.Message, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) GetSyncLogs(sessionId int) (*[]sync.SyncLogs, error) {
	rows, err := r.db.Query("SELECT id, tableName, successData, failedData, message, createdAt FROM sync_logs where sessionId = ?", sessionId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var syncLogs []sync.SyncLogs
	for rows.Next() {
		var s sync.SyncLogs
		err := rows.Scan(&s.ID, &s.TableName, &s.SuccessData, &s.FailedData, &s.Message, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		syncLogs = append(syncLogs, s)
	}

	return &syncLogs, nil
}
