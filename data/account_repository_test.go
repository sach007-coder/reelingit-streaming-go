package data

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestAccounts(t *testing.T) {
	db := testDB(t)
	repo := NewAccountRepository(db)
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	t.Cleanup(func() { db.Exec(`DELETE FROM users WHERE email = $1`, email) })

	user, err := repo.Register("Test", email, "password1")
	if err != nil || user.ID == 0 {
		t.Fatalf("register: %+v, %v", user, err)
	}
	if _, err := repo.Register("Again", email, "password2"); !errors.Is(err, ErrUserAlreadyExists) {
		t.Errorf("second registration: %v", err)
	}

	var stored string
	if err := db.QueryRow(`SELECT password_hashed FROM users WHERE id = $1`, user.ID).Scan(&stored); err != nil || stored == "password1" {
		t.Errorf("password must be stored hashed (%v)", err)
	}

	if got, err := repo.Authenticate(email, "password1"); err != nil || got != user {
		t.Errorf("login: %+v, %v", got, err)
	}
	if _, err := repo.Authenticate(email, "password2"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("wrong password: %v", err)
	}
	if got, err := repo.GetUser(user.ID); err != nil || got != user {
		t.Errorf("GetUser: %+v, %v", got, err)
	}

	if _, err := db.Exec(`UPDATE users SET time_deleted = now() WHERE id = $1`, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Authenticate(email, "password1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("deleted user can log in: %v", err)
	}
	if _, err := repo.GetUser(user.ID); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("deleted user is returned: %v", err)
	}
}
