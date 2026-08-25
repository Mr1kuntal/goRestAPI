package service

import (
	"context"
	"crudAPI/internal/dto"
	"crudAPI/internal/model"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var ErrEmailTaken = errors.New("email already registered")

func (p *postgresdb) AccountSignup(ctx context.Context, req dto.SignupRequest) (model.Account, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.Account{}, err
	}

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Account{}, err
	}
	defer tx.Rollback()

	res := tx.QueryRowContext(
		ctx,
		`
		insert into accounts (Email, Password_hash)
		values ($1,$2)
		returning ID, Email, Role;
		`,
		req.Email,
		string(hash),
	)

	var acc model.Account
	if err := res.Scan(&acc.ID, &acc.Email, &acc.Role); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Account{}, ErrEmailTaken
		}
		return model.Account{}, err
	}

	if err = tx.Commit(); err != nil {
		return model.Account{}, err
	}

	return acc, nil
}

// AccountGetByID re-fetches an account by ID. Used on refresh so a role
// change or account update takes effect on the very next refresh, instead
// of waiting for the old access token to expire on its own.
func (p *postgresdb) AccountGetByID(ctx context.Context, id int) (model.Account, error) {
	var acc model.Account

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Account{}, err
	}
	defer tx.Rollback()

	res := tx.QueryRowContext(
		ctx,
		`select ID, Email, Role, Password_hash from accounts where ID=$1`,
		id,
	)

	if err := res.Scan(&acc.ID, &acc.Email, &acc.Role, &acc.PasswordHash); err != nil {
		return model.Account{}, err
	}

	if err = tx.Commit(); err != nil {
		return model.Account{}, err
	}

	return acc, nil
}

func (p *postgresdb) AccountGetByEmail(ctx context.Context, email string) (model.Account, error) {
	var acc model.Account

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Account{}, err
	}
	defer tx.Rollback()

	res := tx.QueryRowContext(
		ctx,
		`select ID, Email, Role, Password_hash from accounts where Email=$1`,
		email,
	)

	if err := res.Scan(&acc.ID, &acc.Email, &acc.Role, &acc.PasswordHash); err != nil {
		return model.Account{}, err
	}

	if err = tx.Commit(); err != nil {
		return model.Account{}, err
	}

	return acc, nil
}