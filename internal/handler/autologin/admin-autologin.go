package autologin

import (
	autologinModel "data-center/internal/models/request/autologin"
	"data-center/internal/service/autologin"

	"github.com/gin-gonic/gin"
)

// ListAdminAutoLoginHandler 获取自动登录列表（管理员）
// @summary 获取自动登录列表（管理员）
// @tags 管理员-自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @success 200 {object} response.Response
// @router /admin/autologin [get]
func ListAdminAutoLoginHandler(c *gin.Context) {
	checkAdmin(c)
	autologin.ListAdminAutoLoginService(c)
}

// GetAdminAutoLoginHandler 获取自动登录详情（管理员）
// @summary 获取自动登录详情（管理员）
// @tags 管理员-自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @param id path int true "自动登录ID"
// @success 200 {object} response.Response
// @router /admin/autologin/{id} [get]
func GetAdminAutoLoginHandler(c *gin.Context) {
	checkAdmin(c)
	id := getId(c)
	autologin.GetAdminAutoLoginService(c, id)
}

// CreateAdminAutoLoginHandler 创建自动登录（管理员）
// @summary 创建自动登录（管理员）
// @tags 管理员-自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @param request body autologinModel.CreateAdminAutoLogin true "创建自动登录请求"
// @success 200 {object} response.Response
// @router /admin/autologin [post]
func CreateAdminAutoLoginHandler(c *gin.Context) {
	checkAdmin(c)
	caal := autologinModel.CreateAdminAutoLogin{}.Parse(c)
	autologin.CreateAdminAutoLoginService(c, caal)
}

// UpdateAdminAutoLoginHandler 更新自动登录（管理员）
// @summary 更新自动登录（管理员）
// @tags 管理员-自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @param id path int true "自动登录ID"
// @param request body autologinModel.UpdateAdminAutoLogin true "更新自动登录请求"
// @success 200 {object} response.Response
// @router /admin/autologin{id} [put]
func UpdateAdminAutoLoginHandler(c *gin.Context) {
	checkAdmin(c)
	id := getId(c)
	uaal := autologinModel.UpdateAdminAutoLogin{}.Parse(c)
	autologin.UpdateAdminAutoLoginService(c, id, uaal)
}

// DeleteAdminAutoLoginHandler 删除自动登录（管理员）
// @summary 删除自动登录（管理员）
// @tags 管理员-自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @param id path int true "自动登录ID"
// @success 200 {object} response.Response
// @router /admin/autologin/ [delete]
func DeleteAdminAutoLoginHandler(c *gin.Context) {
	checkAdmin(c)
	id := getId(c)
	autologin.DeleteAdminAutoLoginService(c, id)
}
