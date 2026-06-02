package models

import "time"

type Route struct {
	ID            int64
	Origin        string
	Destination   string
	Distance      float64
	EstimatedTime string
	Waypoints     string
	CreatedAt     time.Time
}
