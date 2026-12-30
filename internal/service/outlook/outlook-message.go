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

func ListOutlookMessageService(c *gin.Context, domain int, record string) {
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
		Get(fmt.Sprintf("%s/api/table/%s/record/%s", teableUrl, domainRow.TableId, record))
	if err != nil {
		sendError(c, err)
	}
	if res.StatusCode() == 200 {
		var result response.OutlookListRecord
		err = json.Unmarshal(res.Body(), &result)
		if err != nil {
			sendError(c, err)
		}
		res, err := resty.
			New().
			R().
			SetAuthScheme("Bearer").
			SetAuthToken(result.Fields.AccessToken).
			Get("https://graph.microsoft.com/v1.0/me/mailfolders/inbox/messages")
		if err != nil {
			sendError(c, err)
		}
		if res.StatusCode() == 200 {
			var result response.OutlookMessage
			err = json.Unmarshal(res.Body(), &result)
			if err != nil {
				sendError(c, err)
			}
			var results []H
			for _, item := range result.Value {
				results = append(results, H{
					"From":         item.From,
					"Sender":       item.Sender,
					"Subject":      item.Subject,
					"Body":         item.Body,
					"Preview":      item.BodyPreview,
					"SentDateTime": item.SentDateTime,
				})
			}
			sendJson(c, 200, "success", results)
		} else {
			sendError(c, fmt.Errorf("%d  %s", res.StatusCode(), res.Status()))
		}
	} else {
		var result response.MailListResponse
		err = json.Unmarshal(res.Body(), &result)
		if err != nil {
			sendError(c, err)
		}
		sendJson(c, result.Status, result.Message, result)
	}
}
