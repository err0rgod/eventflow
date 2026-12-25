package auth

import (
	"net/http"

	"github.com/err0rgod/eventflow/database"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Login checks credentials and, on success, stores the user id in
// the signed session cookie that the protected routes read.
func Login(c *gin.Context) {
	var body struct {
		UserId   string `json:"user_id"`
		Password string `json:"password"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	if err := database.GetUser(body.UserId, body.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid userId or password"})
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", body.UserId)
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "session failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
