package database

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

var db *sql.DB

func init() {
	dba, err := sql.Open("sqlite3", "./data.sqlite")
	if err != nil {
		panic(err)
	}
	db = dba
	createTable()
}

func ConnDB() *sql.DB {
	return db
}

func createTable() {
	_, err := db.Exec("CREATE TABLE IF NOT EXISTS session (id INTEGER PRIMARY KEY, code TEXT, name TEXT, email TEXT, password TEXT, role TEXT, loginAt INTEGER)")
	if err != nil {
		panic(err)
	}

	_, err = db.Exec("DELETE FROM sync_sessions")
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS sync_sessions (id INTEGER PRIMARY KEY, syncType TEXT, createdAt INTEGER, createdBy TEXT, startDate INTEGER, endDate INTEGER, message TEXT, status TEXT)")
	if err != nil {
		panic(err)
	}

	_, err = db.Exec("CREATE TABLE IF NOT EXISTS sync_logs (id INTEGER PRIMARY KEY, sessionId INTEGER, tableName TEXT, successData INTEGER, failedData INTEGER, message TEXT, createdAt INTEGER)")
	if err != nil {
		panic(err)
	}

	_, err = db.Exec("CREATE TABLE IF NOT EXISTS data_siswa (id INTEGER PRIMARY KEY, NIS TEXT, namaLengkap TEXT, jenisKelamin TEXT, tempatLahir TEXT, tglLahir INTEGER, kelas TEXT, angkatan TEXT, alamat TEXT, namaAyah TEXT, namaIbu TEXT, phoneOrtu TEXT, email TEXT, status TEXT, synced BOOLEAN DEFAULT 0, createdBy TEXT, createdAt INTEGER, keyData TEXT UNIQUE)")
	if err != nil {
		panic(err)
	}
}
