package sync

type Repository interface {
	GetSync(id int) (*Sync, error)
	GetSyncByStatus(status string) (*Sync, error)
	GetSyncs() (*[]Sync, error)
	GetSyncLogs(sessionId int) (*[]SyncLogs, error)
	CreateSync(sync *Sync) (int64, error)
	UpdateSync(sync *Sync) error
	CreateSyncLogs(syncLogs *SyncLogs) error
	PostGoogleSheet(sheet string, payload any) error
	GetGoogleSheet(sheet, createdBy string, result *interface{}) error
}
