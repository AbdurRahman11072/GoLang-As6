package models

import "gorm.io/gorm"

const (
	ReservationActive    = "active"
	ReservationCompleted = "completed"
	ReservationCancelled = "cancelled"
)

type Reservation struct {
	gorm.Model
	UserID       uint        `json:"user_id" gorm:"not null"`
	User         User        `json:"user"`
	ZoneID       uint        `json:"zone_id" gorm:"not null"`
	Zone         ParkingZone `json:"zone"`
	LicensePlate string      `json:"license_plate" gorm:"type:varchar(15);not null"`
	Status       string      `json:"status" gorm:"type:varchar(20);not null;default:'active'"`
}
