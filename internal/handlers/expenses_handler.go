package handlers

import (
	"go_server_mysql/internal/db"
	"go_server_mysql/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Get
func GetExpenses(c *gin.Context) {
	// Add Sql script
	rows, err := db.DB.Query("SELECT * FROM expenses")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var expenses []models.Expenses
	for rows.Next() {
		var expense models.Expenses
		if err := rows.Scan(&expense.Expense_Id, &expense.Item, &expense.Cost); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		expenses = append(expenses, expense)
	}

	c.JSON(http.StatusOK, expenses)
}

func GetExpenseById(c *gin.Context) {
	// Define expense id
	expenseId := c.Param("id")

	// Create Variable for keep data
	var expense models.Expenses

	// Add Sql Script for query by id
	err := db.DB.QueryRow("SELECT * FROM expenses Where expense_id = ?", expenseId).Scan(&expense.Expense_Id, &expense.Item, &expense.Cost)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Expense not found"})
		return
	}

	c.JSON(http.StatusOK, expense)

}

func CreateExpense(c *gin.Context) {
	newExpense := models.Expenses{}

	if err := c.ShouldBind(&newExpense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "All field are required."})
		return
	}

	newExpense.Expense_Id = uuid.NewString()

	_, err := db.DB.Exec("INSERT INTO expenses ( expense_id, item, cost ) VALUES (?, ?, ?)", newExpense.Expense_Id, newExpense.Item, newExpense.Cost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal Server Error!!"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Expense created successfully", "data": newExpense})

}

func UpdateExpense(c *gin.Context) {
	expenseId := c.Param("id")
	expense := models.Expenses{Expense_Id: expenseId}

	if err := c.ShouldBind(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "All field are required."})
		return
	}

	_, err := db.DB.Exec("UPDATE expenses SET item = ?, cost = ? WHERE expense_id = ?", expense.Item, expense.Cost, expenseId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal Server Error!!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Expense updated successfully", "data": expense})
}

func DeleteExpense(c *gin.Context) {
	expenseId := c.Param("id")

	_, err := db.DB.Exec("DELETE FROM expenses WHERE expense_id = ?", expenseId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to delete this expense"})
	}

	c.JSON(http.StatusOK, gin.H{"message": "Expense deleted successfully"})
}
