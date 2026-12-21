package server

import (
	"fmt"
	"net/http"

	"github.com/err0rgod/eventflow/database"
	"github.com/err0rgod/eventflow/webhook"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)


func whVerify(c *gin.Context) {
	payload, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest,
				gin.H{"error":"failed to read body"})
			return 
	}
	if err := webhook.Verify(payload, c.Request.Header); err != nil {
		c.JSON(http.StatusUnauthorized,
			gin.H{"error":"invalid webhook url"})
		return
	}
	fmt.Println("Verification passed",string(payload))
	c.JSON(http.StatusOK,
		gin.H{"status":"OK"})
	
}

func homePage(c *gin.Context) {
	c.JSON(http.StatusOK, "Hellow bro")
}

func addApplications(c *gin.Context) {
	session := sessions.Default(c)
	userId, ok := session.Get("user_id").(string)
	if !ok || userId == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error":"not logged in"})
		return
	}

	var body struct {
		Application string `json:"application"`
	}
	if err := c.BindJSON(&body); err != nil || body.Application == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error":"could not add application"})
		return
	}

	if err := database.AddApplications(body.Application, userId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"could not add application"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"ok"})
}