package outlook

import (
	"data-center/internal/service/outlook"

	"github.com/gin-gonic/gin"
)

func ListOutlookMessageHandler(c *gin.Context) {
	checkPermission(c, "outlook.message")
	outlook.ListOutlookMessageService(c)
}

func GetOutlookMessageHandler(c *gin.Context) {
	checkPermission(c, "outlook.message")
	id := getId(c)
	outlook.GetOutlookMessageService(c, id)
}
