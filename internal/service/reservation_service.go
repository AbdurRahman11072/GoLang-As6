package service

import (
	"spotsync/internal/dto"
	"spotsync/internal/repository"
)

type ReservationService struct {
	reservationRepo repository.ReservationRepository
}

func NewReservationService(reservationRepo repository.ReservationRepository) *ReservationService {
	return &ReservationService{
		reservationRepo: reservationRepo,
	}
}

func (s *ReservationService) Reserve(userID uint, req dto.CreateReservationRequest) (*dto.ReservationResponse, error) {
	reservation, err := s.reservationRepo.CreateWithCapacityCheck(userID, req.ZoneID, req.LicensePlate)
	if err != nil {
		return nil, err
	}
	return &dto.ReservationResponse{
		ID:           reservation.ID,
		UserID:       reservation.UserID,
		ZoneID:       reservation.ZoneID,
		LicensePlate: reservation.LicensePlate,
		Status:       reservation.Status,
		CreatedAt:    reservation.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:    reservation.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *ReservationService) GetMyReservations(userID uint) ([]dto.MyReservationResponse, error) {
	reservations, err := s.reservationRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	var responses []dto.MyReservationResponse
	for _, r := range reservations {
		resp := dto.MyReservationResponse{
			ID:           r.ID,
			LicensePlate: r.LicensePlate,
			Status:       r.Status,
			CreatedAt:    r.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
		resp.Zone.ID = r.Zone.ID
		resp.Zone.Name = r.Zone.Name
		resp.Zone.Type = r.Zone.Type
		responses = append(responses, resp)
	}
	return responses, nil
}

func (s *ReservationService) CancelReservation(userID, reservationID uint) error {
	reservation, err := s.reservationRepo.GetByID(reservationID)
	if err != nil {
		return err
	}

	if reservation.UserID != userID {
		return repository.ErrForbidden
	}

	if reservation.Status == "cancelled" {
		return repository.ErrReservationCancelled
	}

	return s.reservationRepo.CancelReservation(reservation)
}

func (s *ReservationService) GetAllReservations() ([]dto.ReservationResponse, error) {
	reservations, err := s.reservationRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var responses []dto.ReservationResponse
	for _, r := range reservations {
		responses = append(responses, dto.ReservationResponse{
			ID:           r.ID,
			UserID:       r.UserID,
			ZoneID:       r.ZoneID,
			LicensePlate: r.LicensePlate,
			Status:       r.Status,
			CreatedAt:    r.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:    r.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return responses, nil
}
