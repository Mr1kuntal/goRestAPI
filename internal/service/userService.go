package service

import (
	"context"
	"crudAPI/internal/dto"
	"crudAPI/internal/model"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

func UserCreation(ctx context.Context, db *sql.DB, req dto.CreateUser) (int, model.User, error) {

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 1, model.User{}, err
	}
	defer tx.Rollback()

	res := tx.QueryRowContext(
		ctx,
		`
		insert into userstable (Username,Age,Hobbies)
		values($1,$2,$3)
		returning ID,Username,Age,Hobbies;
		`,
		req.Username,
		req.Age,
		req.Hobbies,
	)

	var tempuser model.User
	err = res.Scan(&tempuser.ID, &tempuser.Username, &tempuser.Age, pq.Array(&tempuser.Hobbies))
	if err != nil {
		return 1, model.User{}, err
	}

	if err = tx.Commit(); err != nil {
		return 1, model.User{}, err
	}

	return tempuser.ID, tempuser, nil
}

func UserGetService(ctx context.Context, db *sql.DB) ([]model.User, error) {
	// var snapshot []model.User
	snapshot := make([]model.User, 0)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return snapshot, err
	}
	defer tx.Rollback()

	res, err := tx.QueryContext(
		ctx,
		`select * from userstable;`,
	)

	if err != nil {
		return snapshot, err
	}

	defer res.Close()

	for res.Next() {
		var tempuser model.User
		err = res.Scan(&tempuser.ID, &tempuser.Username, &tempuser.Age, pq.Array(&tempuser.Hobbies))
		if err != nil {
			return snapshot, err
		}
		snapshot = append(snapshot, tempuser)
	}

	if err = res.Err(); err != nil {
		return snapshot, err
	}

	if err = tx.Commit(); err != nil {
		return snapshot, err
	}

	return snapshot, nil

}

func UserGetServiceId(ctx context.Context, db *sql.DB, id int) (model.User, error) {
	var tempuser model.User
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()

	res := tx.QueryRowContext(
		ctx,
		`select * from userstable where ID=$1`,
		id,
	)

	err = res.Scan(&tempuser.ID, &tempuser.Username, &tempuser.Age, pq.Array(&tempuser.Hobbies))
	if err != nil {
		return model.User{}, err
	}

	if err = tx.Commit(); err != nil {
		return model.User{}, err
	}

	return tempuser, nil
}

func UserUpdateService(ctx context.Context, db *sql.DB, id int, req dto.UpdateUserRequest) error {

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.Username != nil {
		setClauses = append(setClauses, fmt.Sprintf("Username=$%d", argIdx))
		args = append(args, *req.Username)
		argIdx++
	}
	if req.Age != nil {
		setClauses = append(setClauses, fmt.Sprintf("Age=$%d", argIdx))
		args = append(args, *req.Age)
		argIdx++
	}
	if req.Hobbies != nil {
		setClauses = append(setClauses, fmt.Sprintf("Hobbies=$%d", argIdx))
		args = append(args, pq.Array(*req.Hobbies)) // or however you're storing hobbies
		argIdx++
	}

	if len(setClauses) == 0 {
		return errors.New("no fields to update")
	}

	query := fmt.Sprintf(
		"update userstable set %s where ID=$%d",
		strings.Join(setClauses, ", "),
		argIdx,
	)
	args = append(args, id)

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	roweff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if roweff == 0 {
		return errors.New("user not found")
	}

	return tx.Commit()
}

func UserDeleteService(ctx context.Context, db *sql.DB, id int) (error){
	tx , err := db.BeginTx(ctx,nil)
	if err!=nil{
		return err
	}
	defer tx.Rollback()

	res , err := tx.ExecContext(
		ctx,
		`delete from userstable where ID=$1`,
		id,
	)
	if err!=nil{
		return err
	}
	roweff, err := res.RowsAffected()
	if err!=nil{
		return err
	}
	if roweff==0{
		return errors.New("user not found")
	}

	if err = tx.Commit();err!=nil{
		return err
	}

	return nil
}