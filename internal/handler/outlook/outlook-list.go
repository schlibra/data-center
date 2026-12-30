package outlook

import (
	"data-center/internal/service/outlook"

	"github.com/gin-gonic/gin"
)

func ListOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	domain := getDomain(c)
	outlook.ListOutlookListService(c, domain)
}
func GetOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	domain := getDomain(c)
	id := getRecord(c)
	outlook.GetOutlookListService(c, domain, id)
}
