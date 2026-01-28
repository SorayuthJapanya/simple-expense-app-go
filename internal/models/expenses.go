package models

type Expenses struct {
	Expense_Id string `json:"expense_id"`
	Item string `json:"item"`
	Cost float64 `json:"cost"`
}