package outlook

import (
	"data-center/pkg/response"

	"github.com/gin-gonic/gin"
)

type CreateOutlookList struct {
	Username     string `json:"username"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Totp         string `json:"totp"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

func (col CreateOutlookList) Parse(c *gin.Context) CreateOutlookList {
	if err := c.ShouldBindJSON(&col); err != nil {
		response.SendError(c, err)
	}
	return col
}

type UpdateOutlookList struct {
	Username     string `json:"username"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Totp         string `json:"totp"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

func (uol UpdateOutlookList) Parse(c *gin.Context) UpdateOutlookList {
	if err := c.ShouldBindJSON(&uol); err != nil {
		response.SendError(c, err)
	}
	return uol
}
