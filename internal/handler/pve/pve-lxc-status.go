package pve

import (
	pveModel "data-center/internal/models/request/pve"
	"data-center/internal/service/pve"

	"github.com/gin-gonic/gin"
)

// GetPveLxcStatusHandler 获取PVE LXC状态
// @Summary 获取PVE LXC状态
// @Tags PVE管理
// @Produce application/json
// @Security BearerAuth
// @param node path string true "节点"
// @param vmId path string true "VM ID"
// @Success 200 {object} response.Response
// @Router /pve/lxc-status/{node}/{vmId} [get]
func GetPveLxcStatusHandler(c *gin.Context) {
	checkAdmin(c)
	node := getNode(c)
	vmId := getVmId(c)
	pve.GetPveLxcStatusService(c, node, vmId)
}

// SetPveLxcStatusHandler 设置PVE LXC状态
// @Summary 设置PVE LXC状态
// @Tags PVE管理
// @Accept application/json
// @Produce application/json
// @Security BearerAuth
// @param node path string true "节点"
// @param vmId path string true "VM ID"
// @param request body pveModel.SetPveLxcStatus true "请求参数"
// @Success 200 {object} response.Response
// @Router /pve/lxc-status/{node}/{vmId} [post]
func SetPveLxcStatusHandler(c *gin.Context) {
	checkAdmin(c)
	node := getNode(c)
	vmId := getVmId(c)
	req := pveModel.SetPveLxcStatus{}.Parse(c)
	pve.SetPveLxcStatusService(c, node, vmId, req.Action)
}
