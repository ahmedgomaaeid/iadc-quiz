package main

import (
	"log"
	"quiz-backend/game"
	"quiz-backend/handlers"
	"quiz-backend/store"
	"quiz-backend/websocket"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	dbStore := store.NewStore(redisClient)
	hub := websocket.NewHub()
	go hub.Run()

	gameLogic := game.NewLogic(dbStore, hub)
	adminHandler := handlers.NewAdminHandler(dbStore, hub)
	quizHandler := handlers.NewQuizHandler(dbStore, hub, gameLogic)
	wsHandler := handlers.NewWebSocketHandler(hub, gameLogic)

	router := gin.Default()

	router.GET("/ws/admin/:quizId", wsHandler.HandleAdminWebSocket)
	router.GET("/ws/user/:quizId/:participantId", wsHandler.HandleUserWebSocket)

	api := router.Group("/api")
	{
		admin := api.Group("/admin")
		{
			admin.POST("/quiz", adminHandler.CreateQuiz)
			admin.POST("/quiz/:quizId/question", adminHandler.AddQuestion)
			admin.POST("/quiz/:quizId/end", adminHandler.EndQuiz)
		}

		quiz := api.Group("/quiz")
		{
			quiz.GET("/:quizId/info", quizHandler.GetQuizInfo)
			quiz.POST("/:quizId/join", quizHandler.JoinQuiz)
			quiz.POST("/:quizId/answer", quizHandler.SubmitAnswer)
		}
	}

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	log.Println("Server started on :8080")
	router.Run(":8080")
}
