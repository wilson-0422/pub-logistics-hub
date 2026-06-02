package handlers

import (
	"fmt"
	"net/http"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func WaybillList(c *gin.Context) {
	waybills, err := services.ListWaybills()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "waybills/list.html", gin.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "waybills/list.html", gin.H{
		"waybills": waybills,
		"username": c.GetString("username"),
	})
}

func WaybillCreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "waybills/create.html", gin.H{
		"username": c.GetString("username"),
	})
}

func WaybillCreate(c *gin.Context) {
	no := fmt.Sprintf("WB%s%04d", c.PostForm("waybill_no_prefix"), parseIntOrDefault(c.PostForm("waybill_no_seq"), 1))
	sender := c.PostForm("sender")
	receiver := c.PostForm("receiver")
	origin := c.PostForm("origin")
	destination := c.PostForm("destination")
	weight := parseFloatOrDefault(c.PostForm("weight"), 0)

	if sender == "" || receiver == "" || origin == "" || destination == "" || weight <= 0 {
		c.HTML(http.StatusBadRequest, "waybills/create.html", gin.H{
			"error":    "请填写所有必填字段",
			"username": c.GetString("username"),
		})
		return
	}

	err := services.CreateWaybill(no, sender, receiver, origin, destination, weight)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "waybills/create.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}
	c.Redirect(http.StatusFound, "/waybills")
}

func WaybillDetail(c *gin.Context) {
	id := parseIntOrDefault(c.Param("id"), 0)
	waybill, err := services.GetWaybill(int64(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "waybills/detail.html", gin.H{
			"error":    "运单不存在",
			"username": c.GetString("username"),
		})
		return
	}
	c.HTML(http.StatusOK, "waybills/detail.html", gin.H{
		"waybill":  waybill,
		"username": c.GetString("username"),
	})
}

func WaybillUpdateStatus(c *gin.Context) {
	id := parseIntOrDefault(c.Param("id"), 0)
	status := c.PostForm("status")
	err := services.UpdateWaybillStatus(int64(id), status)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "waybills/detail.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}
	c.Redirect(http.StatusFound, fmt.Sprintf("/waybills/%d", id))
}

func parseFloatOrDefault(s string, def float64) float64 {
	var v float64
	_, err := fmt.Sscanf(s, "%f", &v)
	if err != nil {
		return def
	}
	return v
}
