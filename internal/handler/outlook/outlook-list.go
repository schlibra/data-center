package outlook

import (
	outlookModel "data-center/internal/models/request/outlook"
	"data-center/internal/service/outlook"

	"github.com/gin-gonic/gin"
)

func ListOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	outlook.ListOutlookListService(c)
}
func GetOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	id := getId(c)
	outlook.GetOutlookListService(c, id)
}
func CreateOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	col := outlookModel.CreateOutlookList{}.Parse(c)
	outlook.CreateOutlookListService(c, col)
}
func UpdateOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	id := getId(c)
	uol := outlookModel.UpdateOutlookList{}.Parse(c)
	outlook.UpdateOutlookListService(c, id, uol)
}
func DeleteOutlookHandler(c *gin.Context) {
	checkPermission(c, "outlook.list")
	id := getId(c)
	outlook.DeleteOutlookListService(c, id)
}
