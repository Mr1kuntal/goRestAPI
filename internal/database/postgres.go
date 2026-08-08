package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"
	"github.com/joho/godotenv"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Pgdbinit()(*sql.DB,error){
	err := godotenv.Load()
	if err != nil{
		return nil,err
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")

	connectionstring := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",dbUser,dbPassword,dbHost,dbPort,dbName)



	db , err := sql.Open("pgx",connectionstring)

	if err != nil{
		return nil,err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	db.SetConnMaxLifetime(
		30 * time.Minute,
	)

	db.SetConnMaxIdleTime(
		5 * time.Minute,
	)

	ctx , cancel := context.WithTimeout(context.Background(),time.Second*5)
	defer cancel()

	err = db.PingContext(ctx)

	if err != nil{
		db.Close()
		return nil,err
	}


	return db,nil

}