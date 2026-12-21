package pve

import (
	pveModel "data-center/internal/models/request/pve"
	"data-center/internal/service/pve"

	"github.com/gin-gonic/gin"
)

// GetPveQemuStatusHandler 获取PVE QEMU状态
// @Summary 获取PVE QEMU状态
// @Tags PVE管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param node path string true "节点"
// @param vmId path string true "VM ID"
// @Success 200 {object} response.Response
// @Router /pve/qemu-status/{node}/{vmId} [get]
func GetPveQemuStatusHandler(c *gin.Context) {
	checkAdmin(c)
	node := getNode(c)
	vmId := getVmId(c)
	pve.GetPveQemuStatusService(c, node, vmId)
}

// SetPveQemuStatusHandler 设置PVE QEMU状态
// @Summary 设置PVE QEMU状态
// @Tags PVE管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param node path string true "节点"
// @param vmId path string true "VM ID"
// @param request body pveModel.SetPveQemuStatus true "请求参数"
// @Success 200 {object} response.Response
// @Router /pve/qemu-status/{node}/{vmId} [post]
func SetPveQemuStatusHandler(c *gin.Context) {
	checkAdmin(c)
	node := getNode(c)
	vmId := getVmId(c)
	req := pveModel.SetPveQemuStatus{}.Parse(c)
	pve.SetPveQemuStatusService(c, node, vmId, req.Action)
}
