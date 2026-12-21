package outlook

import (
	"data-center/internal/models/request/outlook"
	"data-center/internal/repository"

	"github.com/gin-gonic/gin"
)

func ListOutlookDomainService(c *gin.Context) {
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	if domains, err := outlookDomain.SelectAll(); err != nil {
		sendError(c, err)
	} else {
		sendJson(c, 200, "success", domains)
	}
}
func GetOutlookDomainService(c *gin.Context, id int) {
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	if domain, err := outlookDomain.SelectById(id); err != nil {
		sendError(c, err)
	} else {
		sendJson(c, 200, "success", domain)
	}
}
func CreateOutlookDomainService(c *gin.Context, cod outlook.CreateOutlookDomain) {
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	if result, err := outlookDomain.Insert(cod.Name, cod.TableId); err != nil {
		sendError(c, err)
	} else {
		sendJson(c, 200, "success", result)
	}
}
func UpdateOutlookDomainService(c *gin.Context, id int, uod outlook.UpdateOutlookDomain) {
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	if _, err := outlookDomain.SelectById(id); err != nil {
		sendError(c, err)
	}
	if nw(c) {
		if result, err := outlookDomain.UpdateById(id, uod.Name, uod.TableId); err != nil {
			sendError(c, err)
		} else {
			sendJson(c, 200, "success", result)
		}
	}
}
func DeleteOutlookDomainService(c *gin.Context, id int) {
	outlookDomain := new(repository.OutlookDomain)
	if err := outlookDomain.New(); err != nil {
		sendError(c, err)
	}
	defer outlookDomain.Close()
	if _, err := outlookDomain.SelectById(id); err != nil {
		sendError(c, err)
	}
	if nw(c) {
		if result, err := outlookDomain.DeleteById(id); err != nil {
			sendError(c, err)
		} else {
			sendJson(c, 200, "success", result)
		}
	}
}
