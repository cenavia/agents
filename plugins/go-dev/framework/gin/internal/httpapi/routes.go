package httpapi

import (
	"example.com/taskapi/internal/tasks"
	"github.com/gin-gonic/gin"
	"net/http"
)

func New(s *tasks.Store) http.Handler {
	r := gin.New()
	r.Use(gin.Recovery())
	_ = r.SetTrustedProxies(nil)
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/api/v1/tasks", func(c *gin.Context) { c.JSON(200, s.List()) })
	r.POST("/api/v1/tasks", func(c *gin.Context) {
		title, status, err := readTitle(c.Writer, c.Request)
		if err != nil {
			c.JSON(status, gin.H{"error": "invalid request"})
			return
		}
		v, err := s.Create(title)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, v)
	})
	return r
}
