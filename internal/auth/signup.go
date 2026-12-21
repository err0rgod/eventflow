package auth

import (
	"net/http"

	"github.com/err0rgod/eventflow/database"
	"github.com/gin-gonic/gin"
)

func Signup(c *gin.Context) {
	var body struct {
		UserId 		string `json:"user_id"`
		Name 		string `json:"name"`
		Password 	string `json:"password"`

	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid body"})
		return
	}

	if err := database.AddUser(body.UserId, body.Name, body.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"could not create user"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status":"ok"})
	
}