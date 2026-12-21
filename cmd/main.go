package main

import (
	"github.com/err0rgod/eventflow/database"
	server "github.com/err0rgod/eventflow/internal"
)

// const secretKey = "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func main() {

	database.SetupDB()
	server.Setup()
}