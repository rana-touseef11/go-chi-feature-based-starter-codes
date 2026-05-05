package user

import (
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/constant"
)

type User struct {
	ID pgtype.UUID

	Name     string
	Email    string
	Password string `json:"-"`
	Phone    string

	Address *string
	Status  *constant.UserStatus

	CreatedAt *time.Time
	UpdatedAt *time.Time
}

func ScanUser(row pgx.Row) (User, error) {
	var u User

	err := row.Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Phone,
		&u.Address,
		&u.Status,
		&u.CreatedAt,
	)

	return u, err
}
