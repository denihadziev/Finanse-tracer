package handlers

import (
	"net/http"
	"strconv"
	"time"

	"finance-tracker/internal/repository"
	"finance-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactions *service.TransactionService
}

func NewTransactionHandler(transactions *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactions: transactions}
}

type transactionRequest struct {
	Amount          float64 `json:"amount" binding:"required"`
	CategoryID      uint    `json:"category_id" binding:"required"`
	Type            string  `json:"type" binding:"required"`
	Description     string  `json:"description"`
	TransactionDate string  `json:"transaction_date" binding:"required"`
}

func (h *TransactionHandler) Create(c *gin.Context) {
	var req transactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	date, err := time.Parse(time.RFC3339, req.TransactionDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "transaction_date must be RFC3339"})
		return
	}

	transaction, err := h.transactions.Create(userIDFromContext(c), req.CategoryID, req.Amount, req.Type, req.Description, date)
	if err != nil {
		c.JSON(statusFromError(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, transaction)
}

func (h *TransactionHandler) List(c *gin.Context) {
	filter := repository.TransactionFilter{}
	filter.Type = c.Query("type")
	if month := c.Query("month"); month != "" {
		if parsed, err := strconv.Atoi(month); err == nil {
			filter.Month = parsed
		}
	}
	if year := c.Query("year"); year != "" {
		if parsed, err := strconv.Atoi(year); err == nil {
			filter.Year = parsed
		}
	}

	items, err := h.transactions.List(userIDFromContext(c), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *TransactionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req transactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	date, err := time.Parse(time.RFC3339, req.TransactionDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "transaction_date must be RFC3339"})
		return
	}

	transaction, err := h.transactions.Update(userIDFromContext(c), uint(id), req.CategoryID, req.Amount, req.Type, req.Description, date)
	if err != nil {
		c.JSON(statusFromError(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, transaction)
}

func (h *TransactionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.transactions.Delete(userIDFromContext(c), uint(id)); err != nil {
		c.JSON(statusFromError(err), gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
