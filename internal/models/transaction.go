package models

import "time"

type Transaction struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          uint      `json:"user_id" gorm:"index;not null"`
	CategoryID      uint      `json:"category_id" gorm:"index;not null"`
	Category        Category  `json:"category,omitempty"`
	Type            string    `json:"type" gorm:"size:20;not null"`
	Amount          float64   `json:"amount" gorm:"type:numeric(12,2);not null"`
	Description     string    `json:"description" gorm:"size:500"`
	TransactionDate time.Time `json:"transaction_date" gorm:"index;not null"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
