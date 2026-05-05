package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newPostgreSQL(db_url string) *DB {
	pool, err := pgxpool.New(context.Background(), db_url)
	if err != nil {
		log.Fatalln("❌ Unable to connect: ", err)
	}

	log.Println("✅ Connected to PostgreSQL DB!")
	return &DB{
		conn: pool,
	}
}
