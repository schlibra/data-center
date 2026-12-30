package outlook

import (
	"data-center/internal/service/outlook"

	"github.com/gin-gonic/gin"
)

func ListOutlookMessageHandler(c *gin.Context) {
	checkPermission(c, "outlook.message")
	domain := getDomain(c)
	record := getRecord(c)
	outlook.ListOutlookMessageService(c, domain, record)
}
