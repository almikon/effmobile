package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/almikon/effmobile/internal/model"
	"github.com/almikon/effmobile/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
	logger  *zap.Logger
}

func NewSubscriptionHandler(s *service.SubscriptionService, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: s,
		logger:  logger,
	}
}

// Create godoc
// @Summary Создать подписку
// @Description Создает новую запись о подписке пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body model.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} model.SubscriptionResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req model.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	sub, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidDateFormat) || errors.Is(err, service.ErrInvalidUUID) {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, toSubscriptionResponse(sub))
}

// GetByID godoc
// @Summary Получить подписку по ID
// @Description Возвращает данные подписки по её ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 200 {object} model.SubscriptionResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	sub, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrSubscriptionNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, service.ErrInvalidUUID) {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toSubscriptionResponse(sub))
}

// Update godoc
// @Summary Обновить подписку
// @Description Обновляет данные существующей подписки
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Param subscription body model.UpdateSubscriptionRequest true "Данные для обновления"
// @Success 200 {object} model.SubscriptionResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req model.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	sub, err := h.service.Update(c.Request.Context(), id, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrSubscriptionNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, service.ErrInvalidDateFormat) || errors.Is(err, service.ErrInvalidUUID) {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toSubscriptionResponse(sub))
}

// Delete godoc
// @Summary Удалить подписку
// @Description Удаляет подписку по ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrSubscriptionNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, service.ErrInvalidUUID) {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
		return
	}

	c.Status(http.StatusNoContent)
}

// List godoc
// @Summary Получить список подписок
// @Description Возвращает список подписок с возможностью фильтрации и пагинации
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "ID пользователя (UUID)"
// @Param service_name query string false "Название сервиса"
// @Param limit query int false "Количество записей" default(10)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} model.ListSubscriptionsResponse
// @Failure 400 {object} model.ErrorResponse
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(c *gin.Context) {
	filter := model.SubscriptionFilter{
		ServiceName: c.Query("service_name"),
		Limit:       10,
		Offset:      0,
	}

	if userIDStr := c.Query("user_id"); userIDStr != "" {
		uid, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error:   "invalid_user_id",
				Message: "user_id must be a valid UUID",
			})
			return
		}
		filter.UserID = &uid
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err == nil && limit > 0 {
			filter.Limit = limit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	subs, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "list_failed",
			Message: err.Error(),
		})
		return
	}

	response := model.ListSubscriptionsResponse{
		Data:   make([]model.SubscriptionResponse, 0, len(subs)),
		Total:  total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}

	for _, sub := range subs {
		response.Data = append(response.Data, toSubscriptionResponse(&sub))
	}

	c.JSON(http.StatusOK, response)
}

// GetTotalCost godoc
// @Summary Подсчитать суммарную стоимость подписок
// @Description Возвращает суммарную стоимость подписок за выбранный период с фильтрацией
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param start_date query string true "Начало периода (MM-YYYY)"
// @Param end_date query string true "Конец периода (MM-YYYY)"
// @Param user_id query string false "ID пользователя (UUID)"
// @Param service_name query string false "Название сервиса"
// @Success 200 {object} model.TotalCostResponse
// @Failure 400 {object} model.ErrorResponse
// @Router /subscriptions/total-cost [get]
func (h *SubscriptionHandler) GetTotalCost(c *gin.Context) {
	var req model.TotalCostRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Error("invalid query parameters", zap.Error(err))
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	resp, err := h.service.GetTotalCost(c.Request.Context(), &req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidDateFormat) || errors.Is(err, service.ErrInvalidUUID) {
			status = http.StatusBadRequest
		}
		c.JSON(status, model.ErrorResponse{
			Error:   "calculation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func toSubscriptionResponse(sub *model.Subscription) model.SubscriptionResponse {
	resp := model.SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   sub.StartDate.Format("01-2006"),
		CreatedAt:   sub.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   sub.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if sub.EndDate != nil {
		endDate := sub.EndDate.Format("01-2006")
		resp.EndDate = &endDate
	}

	return resp
}
