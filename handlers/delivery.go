package handlers

import (
	"net/http"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func DeliveryList(c *gin.Context) {
	deliveries, err := services.ListDeliveries()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "deliveries/list.html", gin.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "deliveries/list.html", gin.H{
		"deliveries": deliveries,
		"username":   c.GetString("username"),
	})
}

func DeliveryConfirmPage(c *gin.Context) {
	waybills, _ := services.ListWaybills()
	var transitWaybills []map[string]interface{}
	for _, w := range waybills {
		if w.Status == "in_transit" {
			transitWaybills = append(transitWaybills, map[string]interface{}{
				"ID":        w.ID,
				"WaybillNo": w.WaybillNo,
				"Origin":    w.Origin,
				"Dest":      w.Destination,
			})
		}
	}
	c.HTML(http.StatusOK, "deliveries/confirm.html", gin.H{
		"waybills": transitWaybills,
		"username": c.GetString("username"),
	})
}

func DeliveryConfirm(c *gin.Context) {
	waybillID := parseIntOrDefault(c.PostForm("waybill_id"), 0)
	receiverName := c.PostForm("receiver_name")
	signature := c.PostForm("signature")
	notes := c.PostForm("notes")

	if waybillID == 0 || receiverName == "" {
		c.HTML(http.StatusBadRequest, "deliveries/confirm.html", gin.H{
			"error":    "请填写运单和收件人信息",
			"username": c.GetString("username"),
		})
		return
	}

	err := services.ConfirmDelivery(int64(waybillID), receiverName, signature, notes)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "deliveries/confirm.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}
	c.Redirect(http.StatusFound, "/deliveries")
}

func DeliveryDetail(c *gin.Context) {
	id := parseIntOrDefault(c.Param("id"), 0)
	delivery, err := services.GetDelivery(int64(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "deliveries/list.html", gin.H{
			"error":    "签收记录不存在",
			"username": c.GetString("username"),
		})
		return
	}
	c.HTML(http.StatusOK, "deliveries/list.html", gin.H{
		"delivery": delivery,
		"username": c.GetString("username"),
	})
}
