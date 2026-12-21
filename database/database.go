package database

import (
	"context"
	"log"

	// "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var DB_URL = "postgres://postgres:root@localhost:5432/eventflow" 
var pool *pgxpool.Pool

func SetupDB() {
	var err error
	pool, err = pgxpool.New(context.Background(), DB_URL)
	if err != nil {
		log.Fatal("DB connection failed: ", err.Error())
	}
}

func AddUser(userId string, name string, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = pool.Exec(context.Background(),
		"insert into users (user_id, name, password) values ($1, $2, $3)",
		userId, name, string(hash))
	return err
}

func GetUser(userId string, password string) error {

	var hash string

	err := pool.QueryRow(context.Background(),
		"select password from users where user_id=$1",userId).Scan(&hash)
	if err != nil {
			return err
	}
		
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

}

func AddApplications(application string, userId string) error {

	_, err := pool.Exec(context.Background(),
		"insert into applications (application, user_id) values($1, $2)", application, userId)
	if err != nil {
		return  err
	}
	return nil
}

// tables we need to make are users, applications, webhooks

// for the initial stage we need to make a func that can register a user and login after that


