package database

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"net"
	"net/url"

	// "github.com/err0rgod/eventflow/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var DB_URL = "postgres://postgres:root@localhost:5432/eventflow" 
var pool *pgxpool.Pool

type Webhook struct {
	URL 	string
	Secret	string
}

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

func AddWebhooks(webhookUrl string, appId string) (string, error) {
	
	u, err := url.Parse(webhookUrl)
	secret := ""
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return  secret, errors.New("https only")
	}

	host := u.Hostname()
	
	if host == "localhost" {
		return  secret, errors.New("Only public webhook urls accepted")
	}
	
	if ip := net.ParseIP(host); ip != nil && (ip.IsPrivate() || ip.IsLoopback())  {
		return  secret, errors.New("Only public webhook urls accepted")
	}

	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return secret, err
	}

	secret = base64.StdEncoding.EncodeToString(raw)

	_, err = pool.Exec(context.Background(),
		"insert into webhooks (webhook_url, app_id, sign_secret) values($1, $2, $3)", webhookUrl, appId, secret)
	if err != nil {
		return  "", err
	}
	
	return secret, nil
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


func GetWebhookURLs(appId string) ([]Webhook, error) {
	rows, err := pool.Query(context.Background(),
		"select webhook_url, sign_secret from webhooks where app_id = $1", appId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhook []Webhook
	for rows.Next() {
		var hook Webhook
		if err := rows.Scan(&hook.URL, &hook.Secret); err != nil {
			return nil, err
		}
		webhook = append(webhook, hook)
	}

	return webhook, rows.Err()
}