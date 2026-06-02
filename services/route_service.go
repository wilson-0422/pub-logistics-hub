package services

import (
	"pub-logistics-hub/config"
	"pub-logistics-hub/models"
)

func ListRoutes() ([]models.Route, error) {
	rows, err := config.DB.Query("SELECT id, origin, destination, distance, estimated_time, waypoints, created_at FROM routes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []models.Route
	for rows.Next() {
		var r models.Route
		err := rows.Scan(&r.ID, &r.Origin, &r.Destination, &r.Distance, &r.EstimatedTime, &r.Waypoints, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		routes = append(routes, r)
	}
	return routes, nil
}

func GetRoute(id int64) (*models.Route, error) {
	var r models.Route
	err := config.DB.QueryRow("SELECT id, origin, destination, distance, estimated_time, waypoints, created_at FROM routes WHERE id = ?", id).
		Scan(&r.ID, &r.Origin, &r.Destination, &r.Distance, &r.EstimatedTime, &r.Waypoints, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func CreateRoute(origin, destination string, distance float64, estTime, waypoints string) error {
	_, err := config.DB.Exec("INSERT INTO routes (origin, destination, distance, estimated_time, waypoints) VALUES (?,?,?,?,?)",
		origin, destination, distance, estTime, waypoints)
	return err
}

func FindRouteByOriginDest(origin, destination string) (*models.Route, error) {
	var r models.Route
	err := config.DB.QueryRow("SELECT id, origin, destination, distance, estimated_time, waypoints, created_at FROM routes WHERE origin = ? AND destination = ?", origin, destination).
		Scan(&r.ID, &r.Origin, &r.Destination, &r.Distance, &r.EstimatedTime, &r.Waypoints, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func CalculateFreight(distance, weight float64) float64 {
	ratePerKmPerKg := 0.5
	return distance * weight * ratePerKmPerKg
}
