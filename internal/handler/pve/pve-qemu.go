package pve

import (
	"data-center/internal/service/pve"

	"github.com/gin-gonic/gin"
)

// ListPveQemuHandler 获取PVE QEMU列表
// @Summary 获取PVE QEMU列表
// @Tags PVE管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /pve/qemu/{node} [get]
// @Param node path string true "节点"
func ListPveQemuHandler(c *gin.Context) {
	checkAdmin(c)
	node := getNode(c)
	pve.ListPveQemuService(c, node)
}
