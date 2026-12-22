package data

import (
	"database/sql"
	"errors"

	"frontendmaster.com/reelingit/models"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Register(name, email, password string) (models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: name, Email: email}
	// The unique index on email decides, so two simultaneous sign-ups cannot both succeed.
	err = r.db.QueryRow(`
		INSERT INTO users (name, email, password_hashed) VALUES ($1, $2, $3)
		ON CONFLICT (email) DO NOTHING
		RETURNING id`, name, email, string(hash)).Scan(&user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrUserAlreadyExists
	}
	return user, err
}

// Authenticate gives the same error for an unknown email and a wrong password.
func (r *AccountRepository) Authenticate(email, password string) (models.User, error) {
	var user models.User
	var hash string
	err := r.db.QueryRow(`
		SELECT id, name, email, password_hashed FROM users
		WHERE email = $1 AND time_deleted IS NULL`, email).
		Scan(&user.ID, &user.Name, &user.Email, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return models.User{}, ErrInvalidCredentials
	}

	_, err = r.db.Exec(`UPDATE users SET last_login = CURRENT_TIMESTAMP WHERE id = $1`, user.ID)
	return user, err
}

func (r *AccountRepository) GetUser(id int) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		SELECT id, name, email FROM users
		WHERE id = $1 AND time_deleted IS NULL`, id).
		Scan(&user.ID, &user.Name, &user.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrUserNotFound
	}
	return user, err
}

// The collection argument is a user_movies.relation_type: "favorite" or "watchlist".

func (r *AccountRepository) GetCollection(userID int, collection string) ([]models.Movie, error) {
	return queryAll(r.db, scanMovie, selectMovies+`
		JOIN user_movies ON movie_id = movies.id
		WHERE user_id = $1 AND relation_type = $2
		ORDER BY time_added DESC`, userID, collection)
}

// SaveToCollection does nothing if the movie is already in the collection.
func (r *AccountRepository) SaveToCollection(userID, movieID int, collection string) error {
	_, err := r.db.Exec(`
		INSERT INTO user_movies (user_id, movie_id, relation_type) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, userID, movieID, collection)

	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Constraint == "user_movies_movie_id_fkey" {
		return ErrMovieNotFound
	}
	return err
}

func (r *AccountRepository) RemoveFromCollection(userID, movieID int, collection string) error {
	_, err := r.db.Exec(`
		DELETE FROM user_movies
		WHERE user_id = $1 AND movie_id = $2 AND relation_type = $3`, userID, movieID, collection)
	return err
}
