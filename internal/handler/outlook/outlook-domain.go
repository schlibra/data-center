package outlook

import (
	outlookModel "data-center/internal/models/request/outlook"
	"data-center/internal/service/outlook"

	"github.com/gin-gonic/gin"
)

func ListOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	outlook.ListOutlookDomainService(c)
}
func GetOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	id := getId(c)
	outlook.GetOutlookDomainService(c, id)
}
func CreateOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	cod := outlookModel.CreateOutlookDomain{}.Parse(c)
	outlook.CreateOutlookDomainService(c, cod)
}
func UpdateOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	id := getId(c)
	uod := outlookModel.UpdateOutlookDomain{}.Parse(c)
	outlook.UpdateOutlookDomainService(c, id, uod)
}
func DeleteOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	id := getId(c)
	outlook.DeleteOutlookDomainService(c, id)
}
