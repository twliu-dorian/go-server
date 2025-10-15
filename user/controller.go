package user

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, svc *Service) {
	g := r.Group("/users")

	// CREATE
	// Create user request
	g.POST("", func(c *gin.Context) {

	})

	// LIST
	// List current users
	g.GET("", func(c *gin.Context) {

	})

	// GET 1
	// Get a user by id
	g.GET("/:id", func(c *gin.Context) {

	})

	// DELETE
	// Delete a user by id
	g.DELETE("/:id", func(c *gin.Context) {

	})

	// AUTH
	// Authenticate the HTTP request
	auth := r.Group("/auth")
	auth.POST("/login", func(c *gin.Context) {

	})
}
