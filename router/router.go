package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hzy/go-short-sighted-journal/controller"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/quote/today", controller.GetTodayQuote)
		api.POST("/record", controller.CreateRecord)
		api.GET("/record/list", controller.ListRecords)
	}

	return r
}
