import { apiBack, apiError } from '@/utils/index.js'
import axios from 'axios'

async function getOpenVPNClientList() {
  try {
    return apiBack(await axios.get('/api/openvpn/client'))
  } catch (e) {
    return apiError(e)
  }
}
async function getOpenVPNClientInfo(id) {
  try {
    return apiBack(await axios.get(`/api/openvpn/client/${id}`))
  } catch (e) {
    return apiError(e)
  }
}
async function kickOpenVPNClient(id) {
  try {
    return apiBack(await axios.delete(`/api/openvpn/client/${id}`))
  } catch (e) {
    return apiError(e)
  }
}
export {
  getOpenVPNClientInfo,
  getOpenVPNClientList,
  kickOpenVPNClient,
}