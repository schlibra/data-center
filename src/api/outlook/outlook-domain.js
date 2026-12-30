import { apiBack, apiError } from '@/utils/index.js'
import axios from 'axios'

export async function listOutlookDomain() {
  try {
    return apiBack(await axios.get("/api/outlook/domain"))
  } catch (e) {
    return apiError(e)
  }
}
export async function getOutlookDomain(id) {
  try {
    return apiBack(await axios.get(`/api/outlook/domain/${id}`))
  } catch (e) {
    return apiError(e)
  }
}
export async function createOutlookDomain(name, table_id) {
  try {
    return apiBack(await axios.post("/api/outlook/domain", {
      name, table_id
    }))
  } catch (e) {
    return apiError(e)
  }
}
export async function updateOutlookDomain(id, name, table_id) {
  try {
    return apiBack(await axios.put(`/api/outlook/domain/${id}`, {
      name, table_id
    }))
  } catch (e) {
    return apiError(e)
  }
}
export async function deleteOutlookDomain(id) {
  try {
    return apiBack(await axios.delete(`/api/outlook/domain/${id}`))
  } catch (e) {
    return apiError(e)
  }
}