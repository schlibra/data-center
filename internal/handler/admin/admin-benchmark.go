package admin

import (
	"data-center/internal/service/admin"

	"github.com/gin-gonic/gin"
)

// DoAdminBenchmarkHandler 执行性能测试（管理员）
// @Summary 执行性能测试（管理员）
// @tags 管理员-性能测试
// @accept application/json
// @produce application/json
// @security BearerAuth
// @success 200 {object} response.Response
// @router /admin/benchmark [post]
func DoAdminBenchmarkHandler(c *gin.Context) {
	checkAdmin(c)
	admin.DoAdminBenchmarkService(c)
}
