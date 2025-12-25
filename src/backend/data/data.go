package data

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/fullstack-go-template/src/backend/data/database"
	"github.com/vcokltfre/fullstack-go-template/src/backend/env"
)

type DB struct {
	*database.Queries
	Conn *pgxpool.Pool
}

func Connect() (*DB, error) {
	conf, err := pgxpool.ParseConfig(env.DatabaseURL)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(context.TODO(), conf)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.TODO()); err != nil {
		return nil, err
	}

	queries := database.New(pool)

	i, err := queries.CreateInit(context.TODO())
	if err != nil {
		return nil, err
	}

	logrus.Infof("Database initialisation complete (init %d)", i.ID)

	return &DB{
		Queries: database.New(pool),
		Conn:    pool,
	}, nil
}

func IsNotFoundError(err error) bool {
	return strings.Contains(err.Error(), "no rows in result set")
}
