package main

import (
	"go_server_mysql/internal/db"
	"go_server_mysql/internal/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to DB
	db.Connect()

	// Create router
	router := gin.Default()

	// Create root router
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello World!"})
	})

	// Create Expenses router
	expensesRouter := router.Group("/api/expenses")
	{
		expensesRouter.GET("/", handlers.GetExpenses)
		expensesRouter.GET("/:id", handlers.GetExpenseById)
		expensesRouter.POST("/", handlers.CreateExpense)
		expensesRouter.PUT("/:id", handlers.UpdateExpense)
		expensesRouter.DELETE("/:id", handlers.DeleteExpense)
	}

	router.Run()
}
