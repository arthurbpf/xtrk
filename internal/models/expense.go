package models

import (
	"time"

	"github.com/google/uuid"
)

func GenerateID() string {
	return uuid.New().String()[:8]
}

type Config struct {
	DefaultSplit map[string]float64 `json:"default_split"`
	Currency     string             `json:"currency"`
	People       []string           `json:"people"`
}

type Expense struct {
	ID          string             `json:"id"`
	Date        string             `json:"date"`
	Amount      float64            `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	PaidBy      string             `json:"paid_by"`
	CustomSplit bool               `json:"custom_split"`
	Split       map[string]float64 `json:"split,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}

type ExpensesFile struct {
	Config   Config    `json:"config"`
	Expenses []Expense `json:"expenses"`
}
