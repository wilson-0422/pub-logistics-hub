package handlers

import (
	"net/http"
	"strconv"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func Dashboard(c *gin.Context) {
	totalWaybills, _ := services.CountAllWaybills()
	pendingWaybills, _ := services.CountWaybillsByStatus("pending")
	transitWaybills, _ := services.CountWaybillsByStatus("in_transit")
	deliveredWaybills, _ := services.CountWaybillsByStatus("delivered")

	totalVehicles, _ := services.CountAllVehicles()
	idleVehicles, _ := services.CountVehiclesByStatus("idle")
	dispatchedVehicles, _ := services.CountVehiclesByStatus("dispatched")

	totalDeliveries, _ := services.CountAllDeliveries()
	totalSettlements, _ := services.CountAllSettlements()
	settledAmount, _ := services.SumSettledAmount()
	pendingAmount, _ := services.SumPendingAmount()

	c.HTML(http.StatusOK, "index.html", gin.H{
		"username":           c.GetString("username"),
		"totalWaybills":      totalWaybills,
		"pendingWaybills":    pendingWaybills,
		"transitWaybills":    transitWaybills,
		"deliveredWaybills":  deliveredWaybills,
		"totalVehicles":      totalVehicles,
		"idleVehicles":       idleVehicles,
		"dispatchedVehicles": dispatchedVehicles,
		"totalDeliveries":    totalDeliveries,
		"totalSettlements":   totalSettlements,
		"settledAmount":      settledAmount,
		"pendingAmount":      pendingAmount,
	})
}

func parseIntOrDefault(s string, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}
