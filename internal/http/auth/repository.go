package auth

import (
	"context"

	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/database"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/http/user"
)

type Repo struct {
	db *database.DB
}

func NewRepo(db_url *database.DB) *Repo {
	return &Repo{
		db: db_url,
	}
}

func (r *Repo) Login(ctx context.Context, email string) (*user.User, error) {
	var u user.User
	err := r.db.QueryRow(ctx,
		`SELECT id, name, email, password, phone, address, status, created_at
		 FROM users
		 WHERE email=$1`,
		email).
		Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Phone, &u.Address, &u.Status, &u.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *Repo) Register(ctx context.Context, u *user.User) (*user.User, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (name, email, password, phone, address)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		u.Name, u.Email, u.Password, u.Phone, u.Address,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return u, nil
}
