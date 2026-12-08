package models

import "time"

// Статусы автомобиля.
const (
	CarStatusAvailable   = "available"   // доступен для занятий
	CarStatusUnavailable = "unavailable" // недоступен (ремонт, ТО и т. п.)
)

// Car — автомобиль автошколы.
type Car struct {
	ID                 int32
	Brand              string
	Model              string
	RegistrationNumber string
	Status             string
	CreatedAt          time.Time
}
