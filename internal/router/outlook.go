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
	list.GET("/:domain", outlook.ListOutlookHandler)
	list.GET("/:domain/:record", outlook.GetOutlookHandler)
}

func initOutlookMessageRouter(router *gin.RouterGroup) {
	message := router.Group("/message")
	message.GET("/:domain/:record", outlook.ListOutlookMessageHandler)
}

func initOutlookRouter(router *gin.RouterGroup) {
	outlookRouter := router.Group("/outlook")
	initOutlookDomainRouter(outlookRouter)
	initOutlookListRouter(outlookRouter)
	initOutlookMessageRouter(outlookRouter)
}
