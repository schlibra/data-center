package outlook

import (
	outlookModel "data-center/internal/models/request/outlook"
	"data-center/internal/service/outlook"

	"github.com/gin-gonic/gin"
)

// ListOutlookDomainHandler 获取Outlook域名列表
// @summary 获取Outlook域名列表
// @tags Outlook-域名管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]models.OutlookDomainTable}
// @router /outlook/domain [get]
func ListOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	outlook.ListOutlookDomainService(c)
}

// GetOutlookDomainHandler 获取Outlook域名详情
// @summary 获取Outlook域名详情
// @tags Outlook-域名管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param id path int true "域名ID"
// @Success 200 {object} response.Response{data=models.OutlookDomainTable}
// @router /outlook/domain/{id} [get]
func GetOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	id := getId(c)
	outlook.GetOutlookDomainService(c, id)
}

// CreateOutlookDomainHandler 创建Outlook域名
// @summary 创建Outlook域名
// @tags Outlook-域名管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param request body outlook.CreateOutlookDomain true "创建Outlook域名"
// @Success 200 {object} response.Response{data=models.OutlookDomainTable}
// @router /outlook/domain [post]
func CreateOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	cod := outlookModel.CreateOutlookDomain{}.Parse(c)
	outlook.CreateOutlookDomainService(c, cod)
}

// UpdateOutlookDomainHandler 更新Outlook域名
// @summary 更新Outlook域名
// @tags Outlook-域名管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param id path int true "域名ID"
// @param request body outlook.UpdateOutlookDomain true "更新Outlook域名"
// @Success 200 {object} response.Response{data=models.OutlookDomainTable}
// @router /outlook/domain/{id} [put]
func UpdateOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	id := getId(c)
	uod := outlookModel.UpdateOutlookDomain{}.Parse(c)
	outlook.UpdateOutlookDomainService(c, id, uod)
}

// DeleteOutlookDomainHandler 删除Outlook域名
// @summary 删除Outlook域名
// @tags Outlook-域名管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param id path int true "域名ID"
// @Success 200 {object} response.Response{data=models.OutlookDomainTable}
// @router /outlook/domain/{id} [delete]
func DeleteOutlookDomainHandler(c *gin.Context) {
	checkPermission(c, "outlook.domain")
	id := getId(c)
	outlook.DeleteOutlookDomainService(c, id)
}
