package handler

import (
	"errors"
	"net/http"
	"spotsync/internal/dto"
	"spotsync/internal/repository"
	"spotsync/internal/service"
	"strconv"

	"github.com/labstack/echo/v5"
)

type ReservationHandler struct {
	reservationService *service.ReservationService
}

func NewReservationHandler(reservationService *service.ReservationService) *ReservationHandler {
	return &ReservationHandler{reservationService: reservationService}
}

func (h *ReservationHandler) Reserve(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			Errors:  "user id not found in context",
		})
	}

	var req dto.CreateReservationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Errors:  err.Error(),
		})
	}

	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Validation failed",
			Errors:  err.Error(),
		})
	}

	response, err := h.reservationService.Reserve(userID, req)
	if err != nil {
		if errors.Is(err, repository.ErrZoneNotFound) {
			return c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Success: false,
				Message: "Zone not found",
				Errors:  err.Error(),
			})
		}
		if errors.Is(err, repository.ErrZoneFull) {
			return c.JSON(http.StatusConflict, dto.ErrorResponse{
				Success: false,
				Message: "Parking zone is full",
				Errors:  err.Error(),
			})
		}
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to reserve parking spot",
			Errors:  err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Reservation confirmed successfully",
		Data:    response,
	})
}

func (h *ReservationHandler) GetMyReservations(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			Errors:  "user id not found in context",
		})
	}

	responses, err := h.reservationService.GetMyReservations(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to retrieve reservations",
			Errors:  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "My reservations retrieved successfully",
		Data:    responses,
	})
}

func (h *ReservationHandler) CancelReservation(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			Errors:  "user id not found in context",
		})
	}

	reservationID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid reservation ID",
			Errors:  err.Error(),
		})
	}

	err = h.reservationService.CancelReservation(userID, uint(reservationID))
	if err != nil {
		if errors.Is(err, repository.ErrReservationNotFound) {
			return c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Success: false,
				Message: "Reservation not found",
				Errors:  err.Error(),
			})
		}
		if errors.Is(err, repository.ErrForbidden) {
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Success: false,
				Message: "Forbidden",
				Errors:  err.Error(),
			})
		}
		if errors.Is(err, repository.ErrReservationCancelled) {
			return c.JSON(http.StatusConflict, dto.ErrorResponse{
				Success: false,
				Message: "Conflict",
				Errors:  err.Error(),
			})
		}
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to cancel reservation",
			Errors:  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "Reservation cancelled successfully",
	})
}

func (h *ReservationHandler) GetAllReservations(c *echo.Context) error {
	responses, err := h.reservationService.GetAllReservations()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to retrieve all reservations",
			Errors:  err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Success: true,
		Message: "All reservations retrieved successfully",
		Data:    responses,
	})
}
