package pve

import (
	"data-center/internal/service/pve"

	"github.com/gin-gonic/gin"
)

// ListPveLxcHandler 获取PVE LXC列表
// @Summary 获取PVE LXC列表
// @Tags PVE管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @Param node path string true "节点"
// @Success 200 {object} response.Response
// @Router /pve/lxc/{node} [get]
func ListPveLxcHandler(c *gin.Context) {
	checkAdmin(c)
	node := getNode(c)
	pve.ListPveLxcService(c, node)
}
