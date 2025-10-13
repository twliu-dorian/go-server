package main

import (
	"log"
	"net/http"
	"time"

	"go-server/db"
	"go-server/user"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Init()
	db.Migrate("migrations")

	store := user.NewStore(db.DB)
	svc := user.NewService(store)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	user.RegisterRoutes(r, svc)

	s := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Println("listening on http://localhost:8080")
	log.Fatal(s.ListenAndServe())
}
