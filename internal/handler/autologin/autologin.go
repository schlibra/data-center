package autologin

import (
	"data-center/internal/service/autologin"

	"github.com/gin-gonic/gin"
)

// ListAutoLoginHandler 获取自动登录列表
// @summary 获取自动登录列表
// @tags 自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @success 200 {object} response.Response
// @router /autologin [get]
func ListAutoLoginHandler(c *gin.Context) {
	checkPermission(c, "autologin.get")
	autologin.ListAutoLoginService(c)
}

// GetAutoLoginHandler 获取自动登录链接
// @summary 获取自动登录链接
// @tags 自动登录
// @accept application/json
// @produce application/json
// @security BearerAuth
// @success 200 {object} response.Response
// @router /autologin/{id} [get]
func GetAutoLoginHandler(c *gin.Context) {
	checkPermission(c, "autologin.get")
	id := getId(c)
	autologin.GetAutoLoginService(c, id)
}
