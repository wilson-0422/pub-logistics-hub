package handlers

import (
	"fmt"
	"net/http"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func VehicleList(c *gin.Context) {
	vehicles, err := services.ListVehicles()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "vehicles/list.html", gin.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "vehicles/list.html", gin.H{
		"vehicles": vehicles,
		"username": c.GetString("username"),
	})
}

func VehicleCreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "vehicles/detail.html", gin.H{
		"username": c.GetString("username"),
	})
}

func VehicleCreate(c *gin.Context) {
	plate := c.PostForm("plate_number")
	vtype := c.PostForm("type")
	capacity := parseFloatOrDefault(c.PostForm("capacity"), 0)
	driver := c.PostForm("driver")
	location := c.PostForm("current_location")

	if plate == "" || vtype == "" || driver == "" {
		c.HTML(http.StatusBadRequest, "vehicles/detail.html", gin.H{
			"error":    "请填写所有必填字段",
			"username": c.GetString("username"),
		})
		return
	}

	err := services.CreateVehicle(plate, vtype, capacity, driver, location)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "vehicles/detail.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}
	c.Redirect(http.StatusFound, "/vehicles")
}

func VehicleDetail(c *gin.Context) {
	id := parseIntOrDefault(c.Param("id"), 0)
	vehicle, err := services.GetVehicle(int64(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "vehicles/detail.html", gin.H{
			"error":    "车辆不存在",
			"username": c.GetString("username"),
		})
		return
	}
	c.HTML(http.StatusOK, "vehicles/detail.html", gin.H{
		"vehicle":  vehicle,
		"username": c.GetString("username"),
	})
}

func VehicleDispatchPage(c *gin.Context) {
	vehicles, _ := services.ListIdleVehicles()
	waybills, _ := services.ListWaybills()
	var pendingWaybills []struct {
		ID        int64
		WaybillNo string
		Origin    string
		Dest      string
	}
	for _, w := range waybills {
		if w.Status == "pending" {
			pendingWaybills = append(pendingWaybills, struct {
				ID        int64
				WaybillNo string
				Origin    string
				Dest      string
			}{w.ID, w.WaybillNo, w.Origin, w.Destination})
		}
	}
	c.HTML(http.StatusOK, "vehicles/dispatch.html", gin.H{
		"vehicles":        vehicles,
		"pendingWaybills": pendingWaybills,
		"username":        c.GetString("username"),
	})
}

func VehicleDispatch(c *gin.Context) {
	vehicleID := parseIntOrDefault(c.PostForm("vehicle_id"), 0)
	waybillID := parseIntOrDefault(c.PostForm("waybill_id"), 0)
	location := c.PostForm("current_location")

	if vehicleID == 0 || waybillID == 0 {
		c.HTML(http.StatusBadRequest, "vehicles/dispatch.html", gin.H{
			"error":    "请选择车辆和运单",
			"username": c.GetString("username"),
		})
		return
	}

	err := services.DispatchVehicle(int64(vehicleID), location)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "vehicles/dispatch.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}

	err = services.AssignVehicleToWaybill(int64(waybillID), int64(vehicleID))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "vehicles/dispatch.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}

	c.Redirect(http.StatusFound, "/waybills")
	fmt.Printf("Dispatched vehicle %d to waybill %d\n", vehicleID, waybillID)
}
