package main

import (
	"github.com/err0rgod/eventflow/database"
	"github.com/err0rgod/eventflow/deliver"
	server "github.com/err0rgod/eventflow/internal"
)

// const secretKey = "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func main() {

	database.SetupDB()
	database.SetupRedis()
	go deliver.StartWorker()
	server.Setup()
}
