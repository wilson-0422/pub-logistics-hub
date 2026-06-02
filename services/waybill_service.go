package services

import (
	"pub-logistics-hub/config"
	"pub-logistics-hub/models"
)

func ListWaybills() ([]models.Waybill, error) {
	rows, err := config.DB.Query("SELECT id, waybill_no, sender, receiver, origin, destination, weight, status, vehicle_id, created_at, updated_at FROM waybills ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var waybills []models.Waybill
	for rows.Next() {
		var w models.Waybill
		var vehicleID *int64
		err := rows.Scan(&w.ID, &w.WaybillNo, &w.Sender, &w.Receiver, &w.Origin, &w.Destination, &w.Weight, &w.Status, &vehicleID, &w.CreatedAt, &w.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if vehicleID != nil {
			w.VehicleID = models.NewNullInt64(*vehicleID)
		}
		waybills = append(waybills, w)
	}
	return waybills, nil
}

func GetWaybill(id int64) (*models.Waybill, error) {
	var w models.Waybill
	var vehicleID *int64
	err := config.DB.QueryRow("SELECT id, waybill_no, sender, receiver, origin, destination, weight, status, vehicle_id, created_at, updated_at FROM waybills WHERE id = ?", id).
		Scan(&w.ID, &w.WaybillNo, &w.Sender, &w.Receiver, &w.Origin, &w.Destination, &w.Weight, &w.Status, &vehicleID, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if vehicleID != nil {
		w.VehicleID = models.NewNullInt64(*vehicleID)
	}
	return &w, nil
}

func CreateWaybill(no, sender, receiver, origin, destination string, weight float64) error {
	_, err := config.DB.Exec("INSERT INTO waybills (waybill_no, sender, receiver, origin, destination, weight, status) VALUES (?,?,?,?,?,?,?)",
		no, sender, receiver, origin, destination, weight, "pending")
	return err
}

func UpdateWaybillStatus(id int64, status string) error {
	_, err := config.DB.Exec("UPDATE waybills SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", status, id)
	return err
}

func AssignVehicleToWaybill(waybillID, vehicleID int64) error {
	_, err := config.DB.Exec("UPDATE waybills SET vehicle_id = ?, status = 'in_transit', updated_at = CURRENT_TIMESTAMP WHERE id = ?", vehicleID, waybillID)
	return err
}

func CountWaybillsByStatus(status string) (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM waybills WHERE status = ?", status).Scan(&count)
	return count, err
}

func CountAllWaybills() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM waybills").Scan(&count)
	return count, err
}
