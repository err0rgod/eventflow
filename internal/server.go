// Package server wires the HTTP API: session middleware, static
// frontend, auth routes, and the product routes.
package server

import (
	"log"

	"github.com/err0rgod/eventflow/internal/auth"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// Setup builds the router and blocks on the listener.
func Setup() {
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// Sessions are signed cookies set at login. The signing key must
	// move to an environment variable before deployment.
	store := cookie.NewStore([]byte("skdfhaisifhosfh"))
	router.Use(sessions.Sessions("session", store))

	router.Static("/static", "./static")
	router.StaticFile("/", "./static/index.html")

	router.POST("/verify", whVerify)

	router.POST("/signup", auth.Signup)

	router.POST("/login", auth.Login)

	router.POST("/add", addApplications)

	router.POST("/addwh", addWebhooks)

	router.POST("/app/:appId", publish)

	log.Fatal(router.Run(":8001"))
}
