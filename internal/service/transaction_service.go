package service

import (
	"errors"
	"strings"
	"time"

	"finance-tracker/internal/models"
	"finance-tracker/internal/repository"
)

var ErrCategoryTypeMismatch = errors.New("transaction type must match category type")
var ErrInvalidAmount = errors.New("amount must be greater than zero")

type TransactionService struct {
	transactions *repository.TransactionRepository
	categories   *CategoryService
}

func NewTransactionService(transactions *repository.TransactionRepository, categories *CategoryService) *TransactionService {
	return &TransactionService{
		transactions: transactions,
		categories:   categories,
	}
}

func (s *TransactionService) Create(userID, categoryID uint, amount float64, transactionType, description string, date time.Time) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	category, err := s.categories.Get(userID, categoryID)
	if err != nil {
		return nil, err
	}

	transactionType = normalizeType(transactionType)
	if transactionType == "" {
		return nil, ErrInvalidCategoryType
	}
	if category.Type != transactionType {
		return nil, ErrCategoryTypeMismatch
	}

	transaction := &models.Transaction{
		UserID:          userID,
		CategoryID:      categoryID,
		Type:            transactionType,
		Amount:          amount,
		Description:     strings.TrimSpace(description),
		TransactionDate: date,
	}
	if err := s.transactions.Create(transaction); err != nil {
		return nil, err
	}
	return s.transactions.FindByIDForUser(transaction.ID, userID)
}

func (s *TransactionService) List(userID uint, filter repository.TransactionFilter) ([]models.Transaction, error) {
	return s.transactions.ListByUser(userID, filter)
}

func (s *TransactionService) Update(userID, id, categoryID uint, amount float64, transactionType, description string, date time.Time) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	transaction, err := s.transactions.FindByIDForUser(id, userID)
	if err != nil {
		return nil, err
	}

	category, err := s.categories.Get(userID, categoryID)
	if err != nil {
		return nil, err
	}

	transactionType = normalizeType(transactionType)
	if transactionType == "" {
		return nil, ErrInvalidCategoryType
	}
	if category.Type != transactionType {
		return nil, ErrCategoryTypeMismatch
	}

	transaction.CategoryID = categoryID
	transaction.Type = transactionType
	transaction.Amount = amount
	transaction.Description = strings.TrimSpace(description)
	transaction.TransactionDate = date

	if err := s.transactions.Update(transaction); err != nil {
		return nil, err
	}
	return s.transactions.FindByIDForUser(id, userID)
}

func (s *TransactionService) Delete(userID, id uint) error {
	return s.transactions.Delete(id, userID)
}
