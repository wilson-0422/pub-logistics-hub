package services

import (
	"pub-logistics-hub/config"
	"pub-logistics-hub/models"
)

func ListVehicles() ([]models.Vehicle, error) {
	rows, err := config.DB.Query("SELECT id, plate_number, type, capacity, driver, status, current_location, created_at FROM vehicles ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []models.Vehicle
	for rows.Next() {
		var v models.Vehicle
		err := rows.Scan(&v.ID, &v.PlateNumber, &v.Type, &v.Capacity, &v.Driver, &v.Status, &v.CurrentLocation, &v.CreatedAt)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, nil
}

func GetVehicle(id int64) (*models.Vehicle, error) {
	var v models.Vehicle
	err := config.DB.QueryRow("SELECT id, plate_number, type, capacity, driver, status, current_location, created_at FROM vehicles WHERE id = ?", id).
		Scan(&v.ID, &v.PlateNumber, &v.Type, &v.Capacity, &v.Driver, &v.Status, &v.CurrentLocation, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func CreateVehicle(plate, vtype string, capacity float64, driver, location string) error {
	_, err := config.DB.Exec("INSERT INTO vehicles (plate_number, type, capacity, driver, status, current_location) VALUES (?,?,?,?,?,?)",
		plate, vtype, capacity, driver, "idle", location)
	return err
}

func DispatchVehicle(vehicleID int64, location string) error {
	_, err := config.DB.Exec("UPDATE vehicles SET status = 'dispatched', current_location = ? WHERE id = ?", location, vehicleID)
	return err
}

func ListIdleVehicles() ([]models.Vehicle, error) {
	rows, err := config.DB.Query("SELECT id, plate_number, type, capacity, driver, status, current_location, created_at FROM vehicles WHERE status = 'idle' ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []models.Vehicle
	for rows.Next() {
		var v models.Vehicle
		err := rows.Scan(&v.ID, &v.PlateNumber, &v.Type, &v.Capacity, &v.Driver, &v.Status, &v.CurrentLocation, &v.CreatedAt)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, nil
}

func CountVehiclesByStatus(status string) (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM vehicles WHERE status = ?", status).Scan(&count)
	return count, err
}

func CountAllVehicles() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM vehicles").Scan(&count)
	return count, err
}
