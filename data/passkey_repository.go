package data

import (
	"database/sql"
	"encoding/json"
	"errors"

	"frontendmaster.com/reelingit/models"
	"github.com/go-webauthn/webauthn/webauthn"
)

type PasskeyRepository struct {
	db *sql.DB
}

// NewPasskeyRepository creates the passkeys table if needed, because the movie data dump does not include it.
func NewPasskeyRepository(db *sql.DB) (*PasskeyRepository, error) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS passkeys (
			id bytea PRIMARY KEY,
			user_id int NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			credential jsonb NOT NULL
		)`)
	return &PasskeyRepository{db: db}, err
}

func (r *PasskeyRepository) GetPasskeyUser(userID int) (models.PasskeyUser, error) {
	user, err := NewAccountRepository(r.db).GetUser(userID)
	if err != nil {
		return models.PasskeyUser{}, err
	}
	passkeys, err := queryAll(r.db, scanPasskey, `SELECT credential FROM passkeys WHERE user_id = $1`, userID)
	return models.PasskeyUser{User: user, Passkeys: passkeys}, err
}

// SavePasskey adds a passkey, or updates it after a login changed its usage counter.
func (r *PasskeyRepository) SavePasskey(userID int, passkey webauthn.Credential) error {
	credential, err := json.Marshal(passkey)
	if err != nil {
		return err
	}
	result, err := r.db.Exec(`
		INSERT INTO passkeys (id, user_id, credential) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET credential = EXCLUDED.credential
		WHERE passkeys.user_id = EXCLUDED.user_id`, passkey.ID, userID, string(credential))
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return errors.Join(errors.New("passkey belongs to another user"), err)
	}
	return nil
}

func scanPasskey(rows *sql.Rows, passkey *webauthn.Credential) error {
	var credential []byte
	if err := rows.Scan(&credential); err != nil {
		return err
	}
	return json.Unmarshal(credential, passkey)
}
