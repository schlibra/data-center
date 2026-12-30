import { apiBack, apiError } from '@/utils/index.js'
import axios from 'axios'

export async function listOutlookMessage(domain, record) {
  try {
    return apiBack(await axios.get(`/api/outlook/message/${domain}/${record}`))
  } catch (e) {
    return apiError(e)
  }
}