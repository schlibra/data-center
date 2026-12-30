import axios from 'axios'
import { apiBack, apiError } from '@/utils'

async function getFrpRuleList() {
  try {
    return apiBack(await axios.get('/api/frp/rule'))
  } catch (e) {
    return apiError(e)
  }
}
async function getFrpRuleInfo(id) {
  try {
    return apiBack(await axios.get(`/api/frp/rule/${id}`))
  } catch (e) {
    return apiError(e)
  }
}
async function createFrpRule(min, max, tokenId) {
  try {
    return apiBack(await axios.post(
      '/api/frp/rule',
      {
        min,
        max,
        token: tokenId,
      },
    ))
  } catch (e) {
    return apiError(e)
  }
}
async function updateFrpRule(id, min, max, tokenId) {
  try {
    return apiBack(await axios.put(
      `/api/frp/rule/${id}`,
      {
        min,
        max,
        token: tokenId,
      },
    ))
  } catch (e) {
    return apiError(e)
  }
}
async function deleteFrpRule(id) {
  try {
    return apiBack(await axios.delete(`/api/frp/rule/${id}`))
  } catch (e) {
    return apiError(e)
  }
}
export {
  getFrpRuleList,
  getFrpRuleInfo,
  updateFrpRule,
  createFrpRule,
  deleteFrpRule
}
