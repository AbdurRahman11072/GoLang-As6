package service

import (
	"spotsync/internal/dto"
	"spotsync/internal/models"
	"spotsync/internal/repository"
)

type ZoneService struct {
	repo repository.ZoneRepository
}

func NewZoneService(repo repository.ZoneRepository) *ZoneService {
	return &ZoneService{repo: repo}
}

func (s *ZoneService) CreateZone(req dto.CreateZoneRequest) (*dto.ZoneResponse, error) {
	zone := models.ParkingZone{
		Name:          req.Name,
		Type:          req.Type,
		TotalCapacity: req.TotalCapacity,
		PricePerHour:  req.PricePerHour,
	}

	if err := s.repo.Create(&zone); err != nil {
		return nil, err
	}

	return &dto.ZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zone.TotalCapacity, // newly created, so all spots available
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:      zone.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *ZoneService) GetAllZones() ([]dto.ZoneResponse, error) {
	zones, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var responses []dto.ZoneResponse
	for _, z := range zones {
		activeCount, err := s.repo.CountActiveReservations(z.ID)
		if err != nil {
			return nil, err
		}
		responses = append(responses, dto.ZoneResponse{
			ID:             z.ID,
			Name:           z.Name,
			Type:           z.Type,
			TotalCapacity:  z.TotalCapacity,
			AvailableSpots: z.TotalCapacity - activeCount,
			PricePerHour:   z.PricePerHour,
			CreatedAt:      z.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	return responses, nil
}

func (s *ZoneService) GetZoneByID(id uint) (*dto.ZoneResponse, error) {
	zone, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	activeCount, err := s.repo.CountActiveReservations(zone.ID)
	if err != nil {
		return nil, err
	}

	return &dto.ZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zone.TotalCapacity - activeCount,
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *ZoneService) UpdateZone(id uint, req dto.UpdateZoneRequest) (*dto.ZoneResponse, error) {
	zone, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		zone.Name = req.Name
	}
	if req.Type != "" {
		zone.Type = req.Type
	}
	if req.TotalCapacity > 0 {
		zone.TotalCapacity = req.TotalCapacity
	}
	if req.PricePerHour > 0 {
		zone.PricePerHour = req.PricePerHour
	}

	if err := s.repo.Update(zone); err != nil {
		return nil, err
	}

	activeCount, err := s.repo.CountActiveReservations(zone.ID)
	if err != nil {
		return nil, err
	}

	return &dto.ZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: zone.TotalCapacity - activeCount,
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:      zone.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *ZoneService) DeleteZone(id uint) error {
	return s.repo.Delete(id)
}
