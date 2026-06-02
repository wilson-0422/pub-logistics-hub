package services

import (
	"pub-logistics-hub/config"
	"pub-logistics-hub/models"
)

func ListDeliveries() ([]models.Delivery, error) {
	rows, err := config.DB.Query("SELECT id, waybill_id, delivered_at, receiver_name, signature, notes, created_at FROM deliveries ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []models.Delivery
	for rows.Next() {
		var d models.Delivery
		err := rows.Scan(&d.ID, &d.WaybillID, &d.DeliveredAt, &d.ReceiverName, &d.Signature, &d.Notes, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, nil
}

func GetDelivery(id int64) (*models.Delivery, error) {
	var d models.Delivery
	err := config.DB.QueryRow("SELECT id, waybill_id, delivered_at, receiver_name, signature, notes, created_at FROM deliveries WHERE id = ?", id).
		Scan(&d.ID, &d.WaybillID, &d.DeliveredAt, &d.ReceiverName, &d.Signature, &d.Notes, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func ConfirmDelivery(waybillID int64, receiverName, signature, notes string) error {
	_, err := config.DB.Exec("INSERT INTO deliveries (waybill_id, delivered_at, receiver_name, signature, notes) VALUES (?, CURRENT_TIMESTAMP, ?, ?, ?)",
		waybillID, receiverName, signature, notes)
	if err != nil {
		return err
	}
	_, err = config.DB.Exec("UPDATE waybills SET status = 'delivered', updated_at = CURRENT_TIMESTAMP WHERE id = ?", waybillID)
	return err
}

func CountAllDeliveries() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM deliveries").Scan(&count)
	return count, err
}
