import { apiBack, apiError } from '@/utils/index.js'
import axios from 'axios'

export async function listOutlookList(domain) {
  try {
    return apiBack(await axios.get(`/api/outlook/list/${domain}`))
  } catch (e) {
    return apiError(e)
  }
}
export async function getOutlookList(domain, record) {
  try {
    return apiBack(await axios.get(`/api/outlook/list/${domain}/${record}`))
  } catch (e) {
    return apiError(e)
  }
}