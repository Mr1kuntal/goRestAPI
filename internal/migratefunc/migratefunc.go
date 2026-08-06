package migratefunc

import (
	"database/sql"
	"errors"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx"

	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func Runmigrations(db *sql.DB) error {
	

	driver, err := pgx.WithInstance(db, &pgx.Config{})
	if err != nil {
		return err
	}
	

	m, err := migrate.NewWithDatabaseInstance("file://migrations","pgx",driver)
	if err != nil {
		return err
	}

	err = m.Up()

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}