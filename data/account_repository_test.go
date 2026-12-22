package data

import (
	"errors"
	"fmt"
	"slices"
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

func TestCollections(t *testing.T) {
	db := testDB(t)
	repo := NewAccountRepository(db)
	newUser := func(name string) int {
		email := fmt.Sprintf("test-%s-%d@example.com", name, time.Now().UnixNano())
		user, err := repo.Register(name, email, "password1")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Exec(`DELETE FROM users WHERE id = $1`, user.ID) })
		return user.ID
	}
	me, other := newUser("me"), newUser("other")

	check := func(step string, user int, collection string, want ...int) {
		t.Helper()
		movies, err := repo.GetCollection(user, collection)
		if err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		got := []int{}
		for _, m := range movies {
			got = append(got, m.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %s = %v, want %v", step, collection, got, want)
		}
	}
	save := func(movie int, collection string) {
		t.Helper()
		if err := repo.SaveToCollection(me, movie, collection); err != nil {
			t.Fatal(err)
		}
	}

	save(1, "favorite")
	save(2, "favorite")
	save(1, "favorite") // saving twice is fine
	save(1, "watchlist")
	check("newest first, no duplicates", me, "favorite", 2, 1)
	check("lists are separate", me, "watchlist", 1)
	check("users are separate", other, "favorite")

	if err := repo.SaveToCollection(me, 99999999, "favorite"); !errors.Is(err, ErrMovieNotFound) {
		t.Errorf("unknown movie: %v", err)
	}
	if err := repo.RemoveFromCollection(other, 1, "favorite"); err != nil {
		t.Error(err)
	}
	check("another user cannot remove my movie", me, "favorite", 2, 1)
	if err := repo.RemoveFromCollection(me, 1, "favorite"); err != nil {
		t.Error(err)
	}
	check("after removing", me, "favorite", 2)
	check("other list is unchanged", me, "watchlist", 1)
}
