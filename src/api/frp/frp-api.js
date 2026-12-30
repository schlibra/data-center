import axios from 'axios'
import { apiBack, apiError } from '@/utils'

async function getFrpClientList() {
  try {
    return apiBack(await axios.get('/api/frp/api/client'))
  } catch (e) {
    return apiError(e)
  }
}

async function getFrpProxyList() {
  try {
    return apiBack(await axios.get('/api/frp/api/proxy'))
  } catch (e) {
    return apiError(e)
  }
}
async function getFrpInfo() {
  try {
    return apiBack(await axios.get('/api/frp/api/info'))
  } catch (e) {
    return apiError(e)
  }
}
export { getFrpProxyList, getFrpClientList, getFrpInfo }