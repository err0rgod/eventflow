package server

// Handlers in this file:
//   whVerify        - legacy demo endpoint, verifies a signed webhook (not part of the product flow)
//   addApplications - creates an application and returns its ingest id
//   addWebhooks     - subscribes a URL to an application, returns the signing secret once
//   publish         - public ingest: queues one delivery per subscriber and returns 200

import (
	"fmt"
	"net/http"

	"github.com/err0rgod/eventflow/database"
	"github.com/err0rgod/eventflow/webhook"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/matoous/go-nanoid/v2"
)

func whVerify(c *gin.Context) {
	payload, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "failed to read body"})
		return
	}
	if err := webhook.Verify(payload, c.Request.Header); err != nil {
		c.JSON(http.StatusUnauthorized,
			gin.H{"error": "invalid webhook url"})
		return
	}
	fmt.Println("Verification passed", string(payload))
	c.JSON(http.StatusOK,
		gin.H{"status": "OK"})

}

func homePage(c *gin.Context) {
	c.JSON(http.StatusOK, "Hellow bro")
}

func addApplications(c *gin.Context) {
	session := sessions.Default(c)
	userId, ok := session.Get("user_id").(string)
	if !ok || userId == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	var body struct {
		Application string `json:"application"`
	}
	if err := c.BindJSON(&body); err != nil || body.Application == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not add application"})
		return
	}

	appId, err := gonanoid.New()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	if err := database.AddApplications(body.Application, userId, appId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not add application, DB error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "appId": appId})
}

func addWebhooks(c *gin.Context) {
	session := sessions.Default(c)
	userId, ok := session.Get("user_id").(string)
	if !ok || userId == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	var body struct {
		WebhookUrl string `json:"webhook"`
		AppId      string `json:"app_id"`
	}
	if err := c.BindJSON(&body); err != nil || body.AppId == "" || body.WebhookUrl == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	if err := database.GetAppIdByUserId(userId, body.AppId); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "action not allowed"})
		return
	}
	secret, err := database.AddWebhooks(body.WebhookUrl, body.AppId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "sign": secret})
}

func publish(c *gin.Context) {
	appId := c.Param("appId")
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
		return
	}

	ok, err := database.AppExists(appId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	}

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "app not found"})
		return
	}

	hooks, err := database.GetWebhookURLs(appId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	}

	for _, hook := range hooks {
		if err := database.EnqueueDelivery(hook, body); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "engueue failed"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
