package frp_admin

import (
	"data-center/internal/service/frp_admin"

	"github.com/gin-gonic/gin"
)

// ProxiesFrpAdminApiHandler 获取全部代理列表（管理员）
// @Summary 获取全部代理列表（管理员）
// @Tags FRP管理-接口
// @accept application/json
// @Produce application/json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]frp.ProxiesFrpApiDataItem}
// @Router /frp/admin/api/proxy [get]
func ProxiesFrpAdminApiHandler(c *gin.Context) {
	checkAdmin(c)
	frp_admin.ProxiesFrpAdminApiService(c)
}

// ClearOfflineFrpAdminApiHandler 清理离线代理（管理员）
// @Summary 清理离线代理（管理员）
// @Tags FRP管理-接口
// @accept application/json
// @Produce application/json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /frp/admin/api/clear [post]
func ClearOfflineFrpAdminApiHandler(c *gin.Context) {
	checkAdmin(c)
	frp_admin.ClearOfflineFrpAdminApiService(c)
}

// ClientsFrpAdminApiHandler 获取全部客户端列表（管理员）
// @Summary 获取全部客户端列表（管理员）
// @accept application/json
// @Tags FRP管理-接口
// @Produce application/json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]frp.ClientsFrpApiDataItem}
// @Router /frp/admin/api/client [get]
func ClientsFrpAdminApiHandler(c *gin.Context) {
	checkAdmin(c)
	frp_admin.ClientsFrpAdminApiService(c)
}
