package models

import "time"

type Waybill struct {
	ID          int64
	WaybillNo   string
	Sender      string
	Receiver    string
	Origin      string
	Destination string
	Weight      float64
	Status      string
	VehicleID   sqlNullInt64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type sqlNullInt64 struct {
	Int64 int64
	Valid bool
}

func NewNullInt64(i int64) sqlNullInt64 {
	return sqlNullInt64{Int64: i, Valid: i > 0}
}
