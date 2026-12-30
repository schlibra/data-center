import axios from 'axios'
import { apiBack, apiError } from '@/utils'

async function getFrpAdminClientList() {
  try {
    return apiBack(await axios.get('/api/frp/admin/api/client'))
  } catch (e) {
    return apiError(e)
  }
}
async function clearOfflineProxyFrpAdmin() {
  try {
    return apiBack(await axios.delete('/api/frp/admin/api/proxy'))
  } catch (e) {
    return apiError(e)
  }
}
async function getFrpAdminProxyList() {
  try {
    return apiBack(await axios.get('/api/frp/admin/api/proxy'))
  } catch (e) {
    return apiError(e)
  }
}
export { getFrpAdminClientList, getFrpAdminProxyList, clearOfflineProxyFrpAdmin }