package service

import (
	"sort"
	"time"

	"finance-tracker/internal/repository"
)

type CategorySummary struct {
	CategoryID   uint    `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Type         string  `json:"type"`
	Total        float64 `json:"total"`
}

type MonthlyPoint struct {
	Month  string  `json:"month"`
	Income float64 `json:"income"`
	Expense float64 `json:"expense"`
}

type AnalyticsResponse struct {
	IncomeTotal   float64           `json:"income_total"`
	ExpenseTotal  float64           `json:"expense_total"`
	Balance       float64           `json:"balance"`
	ByCategory    []CategorySummary `json:"by_category"`
	MonthlyTrend  []MonthlyPoint    `json:"monthly_trend"`
}

type AnalyticsService struct {
	transactions *repository.TransactionRepository
}

func NewAnalyticsService(transactions *repository.TransactionRepository) *AnalyticsService {
	return &AnalyticsService{transactions: transactions}
}

func (s *AnalyticsService) GetAnalytics(userID uint, month, year int) (*AnalyticsResponse, error) {
	filter := repository.TransactionFilter{
		Month: month,
		Year:  year,
	}
	transactions, err := s.transactions.ListByUser(userID, filter)
	if err != nil {
		return nil, err
	}

	byCategoryMap := make(map[string]*CategorySummary)
	trendMap := make(map[string]*MonthlyPoint)
	response := &AnalyticsResponse{
		ByCategory:   make([]CategorySummary, 0),
		MonthlyTrend: make([]MonthlyPoint, 0),
	}

	for _, tx := range transactions {
		switch tx.Type {
		case "income":
			response.IncomeTotal += tx.Amount
		case "expense":
			response.ExpenseTotal += tx.Amount
		}

		categoryKey := tx.Type + ":" + tx.Category.Name
		if _, exists := byCategoryMap[categoryKey]; !exists {
			byCategoryMap[categoryKey] = &CategorySummary{
				CategoryID:   tx.CategoryID,
				CategoryName: tx.Category.Name,
				Type:         tx.Type,
			}
		}
		byCategoryMap[categoryKey].Total += tx.Amount

		monthKey := tx.TransactionDate.Format("2006-01")
		if _, exists := trendMap[monthKey]; !exists {
			trendMap[monthKey] = &MonthlyPoint{Month: monthKey}
		}
		if tx.Type == "income" {
			trendMap[monthKey].Income += tx.Amount
		} else {
			trendMap[monthKey].Expense += tx.Amount
		}
	}

	response.Balance = response.IncomeTotal - response.ExpenseTotal
	for _, item := range byCategoryMap {
		response.ByCategory = append(response.ByCategory, *item)
	}
	for _, point := range sortedTrendPoints(trendMap) {
		response.MonthlyTrend = append(response.MonthlyTrend, point)
	}
	return response, nil
}

func sortedTrendPoints(points map[string]*MonthlyPoint) []MonthlyPoint {
	keys := make([]string, 0, len(points))
	for key := range points {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	result := make([]MonthlyPoint, 0, len(keys))
	for _, key := range keys {
		result = append(result, *points[key])
	}
	return result
}

type MonthlyReport struct {
	Month                string            `json:"month"`
	IncomeTotal          float64           `json:"income_total"`
	ExpenseTotal         float64           `json:"expense_total"`
	Balance              float64           `json:"balance"`
	TransactionCount     int               `json:"transaction_count"`
	TopExpenseCategories []CategorySummary `json:"top_expense_categories"`
}

func (s *AnalyticsService) MonthlyReport(userID uint, current time.Time) (*MonthlyReport, error) {
	analytics, err := s.GetAnalytics(userID, int(current.Month()), current.Year())
	if err != nil {
		return nil, err
	}

	transactions, err := s.transactions.ListByUser(userID, repository.TransactionFilter{
		Month: int(current.Month()),
		Year:  current.Year(),
	})
	if err != nil {
		return nil, err
	}

	report := &MonthlyReport{
		Month:                current.Format("2006-01"),
		IncomeTotal:          analytics.IncomeTotal,
		ExpenseTotal:         analytics.ExpenseTotal,
		Balance:              analytics.Balance,
		TransactionCount:     len(transactions),
		TopExpenseCategories: make([]CategorySummary, 0),
	}
	for _, item := range analytics.ByCategory {
		if item.Type == "expense" {
			report.TopExpenseCategories = append(report.TopExpenseCategories, item)
		}
	}
	return report, nil
}
