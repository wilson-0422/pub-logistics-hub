package models

import "time"

type Vehicle struct {
	ID              int64
	PlateNumber     string
	Type            string
	Capacity        float64
	Driver          string
	Status          string
	CurrentLocation string
	CreatedAt       time.Time
}
