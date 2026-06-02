package models

import "time"

type Settlement struct {
	ID            int64
	WaybillID     int64
	Amount        float64
	PaymentMethod string
	Status        string
	SettledAt     *time.Time
	CreatedAt     time.Time
}
