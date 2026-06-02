package handlers

import (
	"net/http"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func SettlementList(c *gin.Context) {
	settlements, err := services.ListSettlements()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "settlements/list.html", gin.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "settlements/list.html", gin.H{
		"settlements": settlements,
		"username":    c.GetString("username"),
	})
}

func SettlementCreatePage(c *gin.Context) {
	waybills, _ := services.ListWaybills()
	c.HTML(http.StatusOK, "settlements/detail.html", gin.H{
		"waybills": waybills,
		"username": c.GetString("username"),
	})
}

func SettlementCreate(c *gin.Context) {
	waybillID := parseIntOrDefault(c.PostForm("waybill_id"), 0)
	amount := parseFloatOrDefault(c.PostForm("amount"), 0)
	paymentMethod := c.PostForm("payment_method")

	if waybillID == 0 || amount <= 0 || paymentMethod == "" {
		c.HTML(http.StatusBadRequest, "settlements/detail.html", gin.H{
			"error":    "请填写所有必填字段",
			"username": c.GetString("username"),
		})
		return
	}

	err := services.CreateSettlement(int64(waybillID), amount, paymentMethod)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "settlements/detail.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}
	c.Redirect(http.StatusFound, "/settlements")
}

func SettlementDetail(c *gin.Context) {
	id := parseIntOrDefault(c.Param("id"), 0)
	settlement, err := services.GetSettlement(int64(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "settlements/detail.html", gin.H{
			"error":    "结算记录不存在",
			"username": c.GetString("username"),
		})
		return
	}
	c.HTML(http.StatusOK, "settlements/detail.html", gin.H{
		"settlement": settlement,
		"username":   c.GetString("username"),
	})
}
