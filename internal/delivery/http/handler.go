package http

import (
	"log/slog"
	"mobile_tt/internal/domain"
	"mobile_tt/internal/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	useCase *usecase.SubscriptionUseCase
	logger  *slog.Logger
}

func NewHandler(useCase *usecase.SubscriptionUseCase, logger *slog.Logger) *Handler {
	return &Handler{
		useCase: useCase,
		logger:  logger,
	}
}

func (h *Handler) CreateSubscription(c *gin.Context) {
	var req CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		h.logger.Warn("invalid user_id format", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user_id format"})
		return
	}

	startDate, err := ParseMonthYear(req.StartDate)
	if err != nil {
		h.logger.Warn("invalid start_date format", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid start_date format, use MM-YYYY"})
		return
	}

	subscription := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
	}

	if req.EndDate != "" {
		endDate, err := ParseMonthYear(req.EndDate)
		if err != nil {
			h.logger.Warn("invalid end_date format", "error", err)
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid end_date format, use MM-YYYY"})
			return
		}
		subscription.EndDate = &endDate
	}

	if err := h.useCase.Create(c.Request.Context(), subscription); err != nil {
		h.logger.Error("failed to create subscription", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, h.toResponse(subscription))
}

func (h *Handler) GetSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("invalid subscription id", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid subscription id"})
		return
	}

	subscription, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("failed to get subscription", "error", err)
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "subscription not found"})
		return
	}

	c.JSON(http.StatusOK, h.toResponse(subscription))
}

func (h *Handler) ListSubscriptions(c *gin.Context) {
	filters := domain.ListFilters{
		Limit:  10,
		Offset: 0,
	}

	if userIDStr := c.Query("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			h.logger.Warn("invalid user_id format", "error", err)
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user_id format"})
			return
		}
		filters.UserID = &userID
	}

	if serviceName := c.Query("service_name"); serviceName != "" {
		filters.ServiceName = &serviceName
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 0 {
			h.logger.Warn("invalid limit", "error", err)
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid limit"})
			return
		}
		filters.Limit = limit
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			h.logger.Warn("invalid offset", "error", err)
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid offset"})
			return
		}
		filters.Offset = offset
	}

	subscriptions, total, err := h.useCase.List(c.Request.Context(), filters)
	if err != nil {
		h.logger.Error("failed to list subscriptions", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	response := ListResponse{
		Data:   make([]SubscriptionResponse, 0, len(subscriptions)),
		Total:  total,
		Limit:  filters.Limit,
		Offset: filters.Offset,
	}

	for _, sub := range subscriptions {
		response.Data = append(response.Data, *h.toResponse(&sub))
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) UpdateSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("invalid subscription id", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid subscription id"})
		return
	}

	var req UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		h.logger.Warn("invalid user_id format", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user_id format"})
		return
	}

	startDate, err := ParseMonthYear(req.StartDate)
	if err != nil {
		h.logger.Warn("invalid start_date format", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid start_date format, use MM-YYYY"})
		return
	}

	subscription := &domain.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
	}

	if req.EndDate != "" {
		endDate, err := ParseMonthYear(req.EndDate)
		if err != nil {
			h.logger.Warn("invalid end_date format", "error", err)
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid end_date format, use MM-YYYY"})
			return
		}
		subscription.EndDate = &endDate
	}

	if err := h.useCase.Update(c.Request.Context(), subscription); err != nil {
		h.logger.Error("failed to update subscription", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.toResponse(subscription))
}

func (h *Handler) DeleteSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("invalid subscription id", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid subscription id"})
		return
	}

	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to delete subscription", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) CalculateTotalCost(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		h.logger.Warn("start_date and end_date are required")
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "start_date and end_date are required"})
		return
	}

	startDate, err := ParseMonthYear(startDateStr)
	if err != nil {
		h.logger.Warn("invalid start_date format", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid start_date format, use MM-YYYY"})
		return
	}

	endDate, err := ParseMonthYear(endDateStr)
	if err != nil {
		h.logger.Warn("invalid end_date format", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid end_date format, use MM-YYYY"})
		return
	}

	filters := domain.TotalCostFilters{
		StartDate: startDate,
		EndDate:   endDate,
	}

	if userIDStr := c.Query("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			h.logger.Warn("invalid user_id format", "error", err)
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid user_id format"})
			return
		}
		filters.UserID = &userID
	}

	if serviceName := c.Query("service_name"); serviceName != "" {
		filters.ServiceName = &serviceName
	}

	totalCost, err := h.useCase.CalculateTotalCost(c.Request.Context(), filters)
	if err != nil {
		h.logger.Error("failed to calculate total cost", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, TotalCostResponse{
		TotalCost: totalCost,
		StartDate: startDateStr,
		EndDate:   endDateStr,
	})
}

func (h *Handler) toResponse(sub *domain.Subscription) *SubscriptionResponse {
	resp := &SubscriptionResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   FormatMonthYear(sub.StartDate),
		CreatedAt:   sub.CreatedAt,
		UpdatedAt:   sub.UpdatedAt,
	}

	if sub.EndDate != nil {
		endDate := FormatMonthYear(*sub.EndDate)
		resp.EndDate = &endDate
	}

	return resp
}
