package server

import (
	"log"

	"github.com/err0rgod/eventflow/internal/auth"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)


func Setup() {
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	store := cookie.NewStore([]byte("skdfhaisifhosfh"))
	router.Use(sessions.Sessions("session", store))

	router.GET("/", homePage)

	router.POST("/verify", whVerify)

	router.POST("/signup", auth.Signup)

	router.POST("/login", auth.Login)

	router.POST("/add", addApplications)

	router.POST("/addwh", addWebhooks)

	router.POST("/app/:appId", publish)
	

	log.Fatal(router.Run(":8001"))
}