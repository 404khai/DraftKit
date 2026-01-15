package main

import (
	"log"

	"draftkit/internal/database"
	"draftkit/internal/handler"
	"draftkit/internal/repository"
	"draftkit/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Could not migrate database: %v", err)
	}

	postRepo := repository.NewPostRepository(db)
	postService := service.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postService)

	r := gin.Default()

	r.POST("/posts", postHandler.CreateDraft)
	r.PUT("/posts/:id", postHandler.UpdateDraft)
	r.GET("/posts/:slug", postHandler.GetPublished)
	r.GET("/posts", postHandler.ListPublished)
	r.POST("/posts/:id/publish", postHandler.Publish)
	r.DELETE("/posts/:id", postHandler.Delete)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
