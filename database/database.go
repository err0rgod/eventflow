package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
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

func AddApplications(application string, userId string, appId string) error {

	_, err := pool.Exec(context.Background(),
		"insert into applications ( application_name, user_id, app_id) values($1, $2, $3)", application, userId, appId)
	if err != nil {
		return  err
	}
	return nil
}

func AddWebhooks(webhookUrl string, appId string) error {

	_, err := pool.Exec(context.Background(),
		"insert into webhooks (webhook_url, app_id) values($1, $2)", webhookUrl, appId)
	if err != nil {
		return  err
	}
	return nil
}

func GetAppIdByUserId(userId string, appId string) error {
	var app string
	
	err := pool.QueryRow(context.Background(),
		"select app_id from applications where user_id=$1 and app_id = $2",userId, appId).Scan(&app)
	if err != nil {
		return  err
	}
	return  nil
}

func AppExists(appId string) (bool, error) {
	var id string
	err := pool.QueryRow(context.Background(),
		"select app_id from applications where app_id = $1",appId).Scan(&id)

	if err == pgx.ErrNoRows {
		return false,nil
	}
	if err != nil {
		return false, err
	}
	return  true, nil
}


func GetWebhookURLs(appId string) ([]string, error) {
	rows, err := pool.Query(context.Background(),
		"select webhook_url from webhooks where app_id = $1", appId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []string
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}

	return urls, rows.Err()
}