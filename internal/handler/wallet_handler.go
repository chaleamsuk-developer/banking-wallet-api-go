package handler

import (
	"errors"
	"net/http"
	"strconv"

	"banking-wallet-api-v2/internal/dto"
	"banking-wallet-api-v2/internal/repository"
	"banking-wallet-api-v2/internal/service"
	"banking-wallet-api-v2/internal/validation"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type WalletHandler struct {
	service *service.WalletService
	logger  *zap.Logger
}

// NewWalletHandler creates a new WalletHandler.
func NewWalletHandler(s *service.WalletService, l *zap.Logger) *WalletHandler {
	return &WalletHandler{
		service: s,
		logger:  l,
	}
}

// Health godoc
// @Summary Check API health
// @Description Check whether the Banking Wallet API is running.
// @Tags Health
// @Produce json
// @Success 200 {object} map[string]string "API is healthy"
// @Router /health [get]
func (h *WalletHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// CreateAccount godoc
// @Summary Create a new bank account
// @Description Create a wallet account for an account owner.
// @Tags Accounts
// @Accept json
// @Produce json
// @Param request body dto.CreateAccountRequest true "Account information"
// @Success 201 {object} dto.CreateAccountRequest "Account created"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 409 {object} map[string]string "Account conflict"
// @Router /api/v1/accounts [post]
func (h *WalletHandler) CreateAccount(c *gin.Context) {
	var req dto.CreateAccountRequest

	// Parse and validate the JSON request.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}

	if err := validation.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create a new account through the service layer.
	account, err := h.service.CreateAccount(req.OwnerName, req.AccountNumber)
	if err != nil {
		h.logger.Error("create account failed", zap.Error(err))
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// GetAccount godoc
// @Summary Get account details
// @Description Retrieve a bank account by its ID.
// @Tags Accounts
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} dto.CreateAccountRequest "Account details"
// @Failure 400 {object} map[string]string "Request failed"
// @Failure 404 {object} map[string]string "Account not found"
// @Router /api/v1/accounts/{id} [get]
func (h *WalletHandler) GetAccount(c *gin.Context) {
	account, err := h.service.GetAccount(c.Param("id"))
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, account)
}

// Deposit godoc
// @Summary Deposit money
// @Description Add money to a bank account.
// @Tags Transactions
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param request body dto.AmountRequest true "Deposit amount"
// @Success 200 {object} dto.AmountRequest "Updated account"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 404 {object} map[string]string "Account not found"
// @Failure 409 {object} map[string]string "Transaction conflict"
// @Router /api/v1/accounts/{id}/deposit [post]
func (h *WalletHandler) Deposit(c *gin.Context) {
	h.changeBalance(c, true)
}

// Withdraw godoc
// @Summary Withdraw money
// @Description Withdraw money from a bank account.
// @Tags Transactions
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param request body dto.AmountRequest true "Withdrawal amount"
// @Success 200 {object} dto.AmountRequest "Updated account"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 404 {object} map[string]string "Account not found"
// @Failure 409 {object} map[string]string "Insufficient funds"
// @Router /api/v1/accounts/{id}/withdraw [post]
func (h *WalletHandler) Withdraw(c *gin.Context) {
	h.changeBalance(c, false)
}

// changeBalance handles deposits and withdrawals.
// It avoids duplicating request parsing and response logic.
func (h *WalletHandler) changeBalance(c *gin.Context, deposit bool) {
	var req dto.AmountRequest

	// Parse and validate the JSON request.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}

	if err := validation.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Execute the requested balance operation.
	var err error
	if deposit {
		err = h.service.Deposit(c.Param("id"), req.AmountCents)
	} else {
		err = h.service.Withdraw(c.Param("id"), req.AmountCents)
	}

	if err != nil {
		h.respondError(c, err)
		return
	}

	// Return the updated account information.
	account, err := h.service.GetAccount(c.Param("id"))
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, account)
}

// Transfer godoc
// @Summary Transfer money between accounts
// @Description Transfer money from one account to another.
// @Tags Transactions
// @Accept json
// @Produce json
// @Param request body dto.TransferRequest true "Transfer information"
// @Success 200 {object} map[string]string "Transfer completed"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 404 {object} map[string]string "Account not found"
// @Failure 409 {object} map[string]string "Transfer conflict or insufficient funds"
// @Router /api/v1/transfers [post]
func (h *WalletHandler) Transfer(c *gin.Context) {
	var req dto.TransferRequest

	// Parse and validate the JSON request.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request"})
		return
	}

	if err := validation.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Execute the transfer through the service layer.
	if err := h.service.Transfer(
		req.FromAccountID,
		req.ToAccountID,
		req.AmountCents,
	); err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "transfer completed"})
}

// ListTransactions godoc
// @Summary List account transactions
// @Description Retrieve transaction history with pagination.
// @Tags Transactions
// @Produce json
// @Param id path string true "Account ID"
// @Param limit query int false "Maximum number of records" default(20)
// @Param offset query int false "Number of records to skip" default(0)
// @Success 200 {object} map[string]interface{} "Transaction history"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 404 {object} map[string]string "Account not found"
// @Router /api/v1/accounts/{id}/transactions [get]
func (h *WalletHandler) ListTransactions(c *gin.Context) {
	// Read pagination parameters from the query string.
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	entries, err := h.service.ListTransactions(c.Param("id"), limit, offset)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  entries,
		"limit":  limit,
		"offset": offset,
	})
}

// respondError converts service and repository errors into HTTP responses.
func (h *WalletHandler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})

	case errors.Is(err, repository.ErrInsufficientFunds):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})

	default:
		h.logger.Warn("request failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}
