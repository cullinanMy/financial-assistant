package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

type GetFinancialSummaryRequest struct {
	FromDate string `json:"fromDate"`
	ToDate   string `json:"toDate"`
}

func (h *Handler) GetFinancialSummary(e *core.RequestEvent) error {
	req := e.Request

	var request GetFinancialSummaryRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		return apis.NewBadRequestError("Invalid request body", err)
	}

	fromDate, err := time.Parse("2006-01-02", request.FromDate)
	if err != nil {
		return apis.NewBadRequestError("Invalid fromDate format. Use YYYY-MM-DD", nil)
	}

	toDate, err := time.Parse("2006-01-02", request.ToDate)
	if err != nil {
		return apis.NewBadRequestError("Invalid toDate format. Use YYYY-MM-DD", nil)
	}

	toDate = time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 23, 59, 59, 0, time.UTC)
	if e.Auth == nil {
		return apis.NewUnauthorizedError("Authentication required", nil)
	}
	userID := e.Auth.Id
	summary, err := h.service.Financial().GetFinancialSummary(userID, fromDate, toDate)
	if err != nil {
		h.logger.Error("failed to get financial summary", "error", err)
		return apis.NewApiError(http.StatusInternalServerError, "Failed to generate financial report", nil)
	}

	return e.JSON(http.StatusOK, map[string]interface{}{
		"code":    http.StatusOK,
		"message": "Success",
		"data":    summary,
	})
}


