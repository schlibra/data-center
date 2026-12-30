package outlook

import (
	"data-center/internal/models/response"
	"data-center/internal/repository"
	"data-center/pkg/utils"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

func ListOutlookListService(c *gin.Context, domain int) {
	cfg, err := utils.LoadConfig()
	if err != nil {
		sendError(c, err)
	}
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	domainRow, err := outlookDomain.SelectById(domain)
	if err != nil {
		sendError(c, err)
	}
	teableUrl := strings.TrimRight(cfg.Teable.Address, "/")
	teableKey := cfg.Teable.Key
	var result response.OutlookList
	_, err = resty.
		New().
		R().
		SetAuthScheme("Bearer").
		SetAuthToken(teableKey).
		SetResult(&result).
		Get(fmt.Sprintf("%s/api/table/%s/record?take=1000", teableUrl, domainRow.TableId))
	if err != nil {
		sendError(c, err)
	}
	var results []H
	for _, item := range result.Records {
		results = append(results, H{
			"id":       item.ID,
			"ID":       item.Fields.ID,
			"username": item.Fields.Username.Title,
			"email":    item.Fields.Email,
		})
	}
	sendJson(c, 200, "Success", results)
}
func GetOutlookListService(c *gin.Context, domain int, id string) {
	cfg, err := utils.LoadConfig()
	if err != nil {
		sendError(c, err)
	}
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	domainRow, err := outlookDomain.SelectById(domain)
	if err != nil {
		sendError(c, err)
	}
	teableUrl := strings.TrimRight(cfg.Teable.Address, "/")
	teableKey := cfg.Teable.Key
	res, err := resty.
		New().
		R().
		SetAuthScheme("Bearer").
		SetAuthToken(teableKey).
		Get(fmt.Sprintf("%s/api/table/%s/record/%s", teableUrl, domainRow.TableId, id))
	if err != nil {
		sendError(c, err)
	}
	if res.StatusCode() == 200 {
		var result response.OutlookListRecord
		err = json.Unmarshal(res.Body(), &result)
		if err != nil {
			sendError(c, err)
		}
		sendJson(c, 200, "Success", H{
			"id":            result.ID,
			"ID":            result.Fields.ID,
			"username":      result.Fields.Username.Title,
			"password":      result.Fields.Password,
			"email":         result.Fields.Email,
			"totp":          result.Fields.Totp,
			"access_token":  result.Fields.AccessToken,
			"refresh_token": result.Fields.RefreshToken,
		})
	} else {
		var result response.MailListResponse
		err = json.Unmarshal(res.Body(), &result)
		if err != nil {
			sendError(c, err)
		}
		sendJson(c, result.Status, result.Message, result)
	}
}
