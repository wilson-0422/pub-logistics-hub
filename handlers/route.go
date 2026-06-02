package handlers

import (
	"net/http"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func RouteList(c *gin.Context) {
	routes, err := services.ListRoutes()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "routes/list.html", gin.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "routes/list.html", gin.H{
		"routes":   routes,
		"username": c.GetString("username"),
	})
}

func RouteCreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "routes/detail.html", gin.H{
		"username": c.GetString("username"),
	})
}

func RouteCreate(c *gin.Context) {
	origin := c.PostForm("origin")
	destination := c.PostForm("destination")
	distance := parseFloatOrDefault(c.PostForm("distance"), 0)
	estTime := c.PostForm("estimated_time")
	waypoints := c.PostForm("waypoints")

	if origin == "" || destination == "" || distance <= 0 {
		c.HTML(http.StatusBadRequest, "routes/detail.html", gin.H{
			"error":    "请填写所有必填字段",
			"username": c.GetString("username"),
		})
		return
	}

	err := services.CreateRoute(origin, destination, distance, estTime, waypoints)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "routes/detail.html", gin.H{
			"error":    err.Error(),
			"username": c.GetString("username"),
		})
		return
	}
	c.Redirect(http.StatusFound, "/routes")
}

func RouteDetail(c *gin.Context) {
	id := parseIntOrDefault(c.Param("id"), 0)
	route, err := services.GetRoute(int64(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "routes/detail.html", gin.H{
			"error":    "路线不存在",
			"username": c.GetString("username"),
		})
		return
	}
	c.HTML(http.StatusOK, "routes/detail.html", gin.H{
		"route":    route,
		"username": c.GetString("username"),
	})
}
