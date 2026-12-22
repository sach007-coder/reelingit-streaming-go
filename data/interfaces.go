package data

import (
	"frontendmaster.com/reelingit/models"
	"github.com/go-webauthn/webauthn/webauthn"
)

type MovieStorage interface {
	GetTopMovies() ([]models.Movie, error)
	GetRandomMovies() ([]models.Movie, error)
	GetMovieByID(id int) (models.Movie, error)
	SearchMoviesByName(name string, order string, genre *int) ([]models.Movie, error)
	GetAllGenres() ([]models.Genre, error)
}

type AccountStorage interface {
	Register(name, email, password string) (models.User, error)
	Authenticate(email, password string) (models.User, error)
	GetUser(id int) (models.User, error)
	GetCollection(userID int, collection string) ([]models.Movie, error)
	SaveToCollection(userID, movieID int, collection string) error
	RemoveFromCollection(userID, movieID int, collection string) error
}

type PasskeyStorage interface {
	GetPasskeyUser(userID int) (models.PasskeyUser, error)
	SavePasskey(userID int, passkey webauthn.Credential) error
}
