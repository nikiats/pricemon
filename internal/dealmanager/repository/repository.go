package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/dealmanager/repository/db"
)

type Repository struct {
	queries *db.Queries
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{queries: db.New(pool)}
}
