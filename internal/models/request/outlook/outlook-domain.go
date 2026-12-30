package outlook

import (
	"data-center/pkg/response"

	"github.com/gin-gonic/gin"
)

type CreateOutlookDomain struct {
	Name    string `json:"name"`
	TableId string `json:"table_id"`
}

func (cod CreateOutlookDomain) Parse(c *gin.Context) CreateOutlookDomain {
	if err := c.ShouldBindJSON(&cod); err != nil {
		response.SendError(c, err)
	}
	return cod
}

type UpdateOutlookDomain struct {
	Name    string `json:"name"`
	TableId string `json:"table_id"`
}

func (uod UpdateOutlookDomain) Parse(c *gin.Context) UpdateOutlookDomain {
	if err := c.ShouldBindJSON(&uod); err != nil {
		response.SendError(c, err)
	}
	return uod
}
