package sync

type Service interface {
	GetData(id int) (*Sync, error)
	GetDatas() (*[]Sync, error)
	GetDataDetails(id int) (*[]SyncLogs, error)
	SyncUploadData(email string) error
	SyncDownloadData(email string) error
}
