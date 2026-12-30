import axios from 'axios'
import { apiBack, apiError } from '@/utils'

async function getFrpTokenList() {
  try {
    return apiBack(await axios.get('/api/frp/token'))
  } catch (e) {
    return apiError(e)
  }
}

async function updateFrpToken(id, name, enable) {
  try {
    return apiBack(await axios.put(
      `/api/frp/token/${id}`,
      {
        enable,
        name,
      },
    ))
  } catch (e) {
    return apiError(e)
  }
}

async function createFrpToken(name) {
  try {
    return apiBack(await axios.post(
      '/api/frp/token',
      {
        name,
      },
    ))
  } catch (e) {
    return apiError(e)
  }
}

async function generateFrpToken(id) {
  try {
    return apiBack(await axios.post(`/api/frp/token/${id}`, {}))
  } catch (e) {
    return apiError(e)
  }
}

async function deleteFrpToken(id) {
  try {
    return apiBack(await axios.delete(`/api/frp/token/${id}`))
  } catch (e) {
    return apiError(e)
  }
}

export { getFrpTokenList, updateFrpToken, createFrpToken, generateFrpToken, deleteFrpToken }