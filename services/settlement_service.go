package services

import (
	"pub-logistics-hub/config"
	"pub-logistics-hub/models"
)

func ListSettlements() ([]models.Settlement, error) {
	rows, err := config.DB.Query("SELECT id, waybill_id, amount, payment_method, status, settled_at, created_at FROM settlements ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var settlements []models.Settlement
	for rows.Next() {
		var s models.Settlement
		err := rows.Scan(&s.ID, &s.WaybillID, &s.Amount, &s.PaymentMethod, &s.Status, &s.SettledAt, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		settlements = append(settlements, s)
	}
	return settlements, nil
}

func GetSettlement(id int64) (*models.Settlement, error) {
	var s models.Settlement
	err := config.DB.QueryRow("SELECT id, waybill_id, amount, payment_method, status, settled_at, created_at FROM settlements WHERE id = ?", id).
		Scan(&s.ID, &s.WaybillID, &s.Amount, &s.PaymentMethod, &s.Status, &s.SettledAt, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func CreateSettlement(waybillID int64, amount float64, paymentMethod string) error {
	_, err := config.DB.Exec("INSERT INTO settlements (waybill_id, amount, payment_method, status) VALUES (?, ?, ?, 'pending')",
		waybillID, amount, paymentMethod)
	return err
}

func CompleteSettlement(id int64) error {
	_, err := config.DB.Exec("UPDATE settlements SET status = 'completed', settled_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	return err
}

func SumSettledAmount() (float64, error) {
	var total float64
	err := config.DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM settlements WHERE status = 'completed'").Scan(&total)
	return total, err
}

func SumPendingAmount() (float64, error) {
	var total float64
	err := config.DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM settlements WHERE status != 'completed'").Scan(&total)
	return total, err
}

func CountAllSettlements() (int, error) {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM settlements").Scan(&count)
	return count, err
}
