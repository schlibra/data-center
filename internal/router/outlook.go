package router

import (
	"data-center/internal/handler/outlook"

	"github.com/gin-gonic/gin"
)

func initOutlookDomainRouter(router *gin.RouterGroup) {
	domain := router.Group("/domain")
	domain.GET("/", outlook.ListOutlookDomainHandler)
	domain.GET("/:id", outlook.GetOutlookDomainHandler)
	domain.POST("/", outlook.CreateOutlookDomainHandler)
	domain.PUT("/:id", outlook.UpdateOutlookDomainHandler)
	domain.DELETE("/:id", outlook.DeleteOutlookDomainHandler)
}
func initOutlookListRouter(router *gin.RouterGroup) {
	list := router.Group("/list")
	list.GET("/", outlook.ListOutlookHandler)
	list.GET("/:id", outlook.GetOutlookHandler)
	list.POST("/", outlook.CreateOutlookHandler)
	list.PUT("/:id", outlook.UpdateOutlookHandler)
	list.DELETE("/:id", outlook.DeleteOutlookHandler)
}

func initOutlookMessageRouter(router *gin.RouterGroup) {
	message := router.Group("/message")
	message.GET("/", outlook.ListOutlookMessageHandler)
	message.GET("/:id", outlook.GetOutlookMessageHandler)
}

func initOutlookRouter(router *gin.RouterGroup) {
	outlookRouter := router.Group("/outlook")
	initOutlookDomainRouter(outlookRouter)
	initOutlookListRouter(outlookRouter)
	initOutlookMessageRouter(outlookRouter)
}
