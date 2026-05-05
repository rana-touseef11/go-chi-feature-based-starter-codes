package user

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/constant"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/database"
)

type Repo struct {
	db *database.DB
}

func NewRepo(db_url *database.DB) *Repo {
	return &Repo{
		db: db_url,
	}
}

func (r *Repo) GetAll(ctx context.Context) ([]User, error) {
	rows, err := r.db.Query(ctx, `SELECT * FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[User])
}

func (r *Repo) Create(ctx context.Context, u *User) (*User, error) {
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

func (r *Repo) GetById(ctx context.Context, id string) (User, error) {
	rows, err := r.db.Query(ctx,
		`SELECT * FROM users
	WHERE id=$1`,
		id)
	if err != nil {
		return User{}, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
}

func (r *Repo) Update(ctx context.Context, id string, u *User) error {
	cmdTag, err := r.db.Exec(ctx,
		`UPDATE users
	SET name=$1, email=$2, phone=$3, address=$4
	WHERE id=$5 AND status!=$6`,
		u.Name, u.Email, u.Phone, u.Address,
		id, constant.UserStatusDeleted)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	cmdTag, err := r.db.Exec(ctx,
		`UPDATE users
	SET status=$1
	WHERE id=$2 AND status!=$1`,
		constant.UserStatusDeleted,
		id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user not found or already deleted")
	}

	return nil
}
