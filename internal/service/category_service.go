package service

import (
	"errors"
	"strings"

	"finance-tracker/internal/models"
	"finance-tracker/internal/repository"

	"gorm.io/gorm"
)

var ErrInvalidCategoryType = errors.New("category type must be income or expense")

type CategoryService struct {
	categories *repository.CategoryRepository
}

func NewCategoryService(categories *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) Create(userID uint, name, categoryType string) (*models.Category, error) {
	categoryType = normalizeType(categoryType)
	if categoryType == "" {
		return nil, ErrInvalidCategoryType
	}

	category := &models.Category{
		UserID: userID,
		Name:   strings.TrimSpace(name),
		Type:   categoryType,
	}
	if err := s.categories.Create(category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) List(userID uint) ([]models.Category, error) {
	return s.categories.ListByUser(userID)
}

func (s *CategoryService) Update(userID, id uint, name, categoryType string) (*models.Category, error) {
	category, err := s.categories.FindByIDForUser(id, userID)
	if err != nil {
		return nil, err
	}

	categoryType = normalizeType(categoryType)
	if categoryType == "" {
		return nil, ErrInvalidCategoryType
	}

	category.Name = strings.TrimSpace(name)
	category.Type = categoryType
	return category, s.categories.Update(category)
}

func (s *CategoryService) Delete(userID, id uint) error {
	return s.categories.Delete(id, userID)
}

func (s *CategoryService) Get(userID, id uint) (*models.Category, error) {
	return s.categories.FindByIDForUser(id, userID)
}

func normalizeType(categoryType string) string {
	switch strings.ToLower(strings.TrimSpace(categoryType)) {
	case "income":
		return "income"
	case "expense":
		return "expense"
	default:
		return ""
	}
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
