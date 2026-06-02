package main

import (
	"pub-logistics-hub/config"
	"pub-logistics-hub/handlers"
	"pub-logistics-hub/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.InitDB()
	defer db.Close()

	config.SeedData(db)

	r := gin.Default()
	r.SetFuncMap(config.TemplateFuncs())
	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static", "./static")

	r.Use(middleware.SetUser())

	r.GET("/login", handlers.LoginPage)
	r.POST("/login", handlers.LoginPost)
	r.GET("/register", handlers.RegisterPage)
	r.POST("/register", handlers.RegisterPost)
	r.GET("/logout", handlers.Logout)

	auth := r.Group("/")
	auth.Use(middleware.RequireAuth())
	{
		auth.GET("/", handlers.Dashboard)
		auth.GET("/dashboard", handlers.Dashboard)

		auth.GET("/waybills", handlers.WaybillList)
		auth.GET("/waybills/create", handlers.WaybillCreatePage)
		auth.POST("/waybills", handlers.WaybillCreate)
		auth.GET("/waybills/:id", handlers.WaybillDetail)
		auth.POST("/waybills/:id/status", handlers.WaybillUpdateStatus)

		auth.GET("/vehicles", handlers.VehicleList)
		auth.GET("/vehicles/create", handlers.VehicleCreatePage)
		auth.POST("/vehicles", handlers.VehicleCreate)
		auth.GET("/vehicles/:id", handlers.VehicleDetail)
		auth.GET("/vehicles/dispatch", handlers.VehicleDispatchPage)
		auth.POST("/vehicles/dispatch", handlers.VehicleDispatch)

		auth.GET("/routes", handlers.RouteList)
		auth.GET("/routes/create", handlers.RouteCreatePage)
		auth.POST("/routes", handlers.RouteCreate)
		auth.GET("/routes/:id", handlers.RouteDetail)

		auth.GET("/deliveries", handlers.DeliveryList)
		auth.GET("/deliveries/confirm", handlers.DeliveryConfirmPage)
		auth.POST("/deliveries/confirm", handlers.DeliveryConfirm)
		auth.GET("/deliveries/:id", handlers.DeliveryDetail)

		auth.GET("/settlements", handlers.SettlementList)
		auth.GET("/settlements/create", handlers.SettlementCreatePage)
		auth.POST("/settlements", handlers.SettlementCreate)
		auth.GET("/settlements/:id", handlers.SettlementDetail)
	}

	r.Run(":8080")
}
