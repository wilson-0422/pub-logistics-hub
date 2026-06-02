package models

import "time"

type Delivery struct {
	ID           int64
	WaybillID    int64
	DeliveredAt  *time.Time
	ReceiverName string
	Signature    string
	Notes        string
	CreatedAt    time.Time
}
