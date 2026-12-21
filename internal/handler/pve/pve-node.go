package pve

import (
	"data-center/internal/service/pve"

	"github.com/gin-gonic/gin"
)

// ListPveNodeHandler 获取PVE节点列表
// @Summary 获取PVE节点列表
// @Tags PVE管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /pve/node [get]
func ListPveNodeHandler(c *gin.Context) {
	checkAdmin(c)
	pve.ListPveNodeService(c)
}
