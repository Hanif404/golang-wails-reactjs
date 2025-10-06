package authrepository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"golang-wails-reactjs/backend/domain/auth"
	"golang-wails-reactjs/backend/domain/user"
	"golang-wails-reactjs/backend/pkg/google"
)

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) auth.Repository {
	return &repo{
		db,
	}
}

var spreadSheetId string = "AKfycbyku_zGSDcFCaqG5cqavItkZjtLO3jpQybI0YnTbIE1cjgkRyt4PUf5MT_enbeURJ2g1Q"

func (r *repo) FindByEmail(email string) (*user.User, error) {
	var user user.User

	// Execute the query
	result := r.db.QueryRow("SELECT id, code, name, loginAt FROM session where email = ?", email)
	err := result.Scan(&user.ID, &user.Code, &user.Name, &user.LoginAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // not found
		}
		return nil, err
	}
	return &user, nil
}

func (r *repo) FindSheetByEmail(email string) (*user.UserResponse, error) {
	var user user.UserResponse

	result, err := google.GetResponse(spreadSheetId, "?email="+email)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(result, &user)
	if err != nil {
		fmt.Printf("Error unmarshaling JSON: %v\n", err)
		return nil, err
	}

	return &user, nil
}

func (r *repo) CreateSession(user *user.User) error {
	_, err := r.db.Exec("INSERT INTO session (code, email, name, password, role, loginAt) VALUES (?, ?, ?, ?, ?, ?)", user.Code, user.Email, user.Name, user.Password, user.Role, user.LoginAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) UpdateSession(user *user.User) error {
	_, err := r.db.Exec("UPDATE session SET code = ?, name = ?, password = ?, role = ?, loginAt = ?  WHERE email = ?", user.Code, user.Name, user.Password, user.Role, user.LoginAt, user.Email)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) DeleteSession(email string) error {
	_, err := r.db.Exec("DELETE FROM session WHERE email = ?", email)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) FindSessionlatest() (*user.User, error) {
	var user user.User

	// Execute the query
	result := r.db.QueryRow("SELECT code FROM session ORDER BY id DESC limit 1")
	err := result.Scan(&user.Code)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // not found
		}
		return nil, err
	}
	return &user, nil
}
