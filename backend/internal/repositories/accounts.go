package repositories

import (
	"database/sql"
	"time"
)

type AccountRepository struct {
	db *sql.DB
}

type Account struct {
	ID 		       int64     `json:"id"`
	Name 		   string    `json:"name"`
	InitialBalance float64   `json:"initial_balance"`
	Currency       string    `json:"currency"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{
		db: db,
	}
}

func (r *AccountRepository) Create(account Account) (int64, error) {
	var id int64

	query := `
		INSERT INTO accounts(
			name,
			initial_balance,
			currency,
			is_active
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		account.Name,
		account.InitialBalance,
		account.Currency,
		account.IsActive,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}