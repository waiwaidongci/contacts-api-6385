package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"contacts-api/internal/handler"
	"contacts-api/internal/middleware"
	"contacts-api/internal/service"
)

// New creates the HTTP router with middleware and API routes.
func New(contactService service.ContactService) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery(), middleware.RequestID(), middleware.Logger(), middleware.CORS())

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	contactHandler := handler.NewContactHandler(contactService)
	v1 := engine.Group("/api/v1")
	{
		contacts := v1.Group("/contacts")
		{
			contacts.GET("", contactHandler.List)
			contacts.POST("", contactHandler.Create)
			contacts.GET("/:id", contactHandler.Get)
			contacts.PUT("/:id", contactHandler.Update)
			contacts.DELETE("/:id", contactHandler.Delete)
		}
	}

	return engine
}
