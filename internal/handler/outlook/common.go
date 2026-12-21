package outlook

import (
	"data-center/internal/handler"
	"data-center/internal/models"
	"data-center/pkg/response"

	"github.com/gin-gonic/gin"
)

type H map[string]any

func sendError(c *gin.Context, err error) {
	response.SendError(c, err)
}

func checkPermission(c *gin.Context, pmsKey string) models.UserTable {
	return handler.CheckPermission(c, pmsKey)
}
func getId(c *gin.Context) int {
	return handler.GetId(c)
}
func getDomain(c *gin.Context) int {
	type ReqDomain struct {
		Domain int `uri:"domain"`
	}
	var reqDomain ReqDomain
	if err := c.ShouldBindUri(&reqDomain); err != nil {
		sendError(c, err)
	}
	return reqDomain.Domain
}
func getRecord(c *gin.Context) string {
	type ReqRecord struct {
		Record string `uri:"record"`
	}
	var reqRecord ReqRecord
	if err := c.ShouldBindUri(&reqRecord); err != nil {
		sendError(c, err)
	}
	return reqRecord.Record
}
