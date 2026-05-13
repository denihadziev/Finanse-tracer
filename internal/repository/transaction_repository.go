package repository

import (
	"finance-tracker/internal/models"
	"time"

	"gorm.io/gorm"
)

type TransactionFilter struct {
	Type  string
	Month int
	Year  int
}

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *TransactionRepository) ListByUser(userID uint, filter TransactionFilter) ([]models.Transaction, error) {
	query := r.db.Preload("Category").Where("user_id = ?", userID)
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.Month > 0 && filter.Year > 0 {
		start := time.Date(filter.Year, time.Month(filter.Month), 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, 0)
		query = query.Where("transaction_date >= ? AND transaction_date < ?", start, end)
	} else if filter.Year > 0 {
		start := time.Date(filter.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(1, 0, 0)
		query = query.Where("transaction_date >= ? AND transaction_date < ?", start, end)
	}

	var transactions []models.Transaction
	err := query.Order("transaction_date desc").Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) FindByIDForUser(id, userID uint) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Preload("Category").Where("id = ? AND user_id = ?", id, userID).First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *TransactionRepository) Update(transaction *models.Transaction) error {
	return r.db.Save(transaction).Error
}

func (r *TransactionRepository) Delete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Transaction{}).Error
}
