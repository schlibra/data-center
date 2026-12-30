import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function listMailMessage(domain, record) {
    try {
        return apiBack(await axios.get(`/api/mail/message/${domain}/${record}`))
    } catch (e) {
        return apiError(e)
    }
}
async function createMailMessage(domain, record, id) {
    try {
        return apiBack(await axios.get(`/api/mail/message/${domain}/${record}/${id}`))
    } catch (e) {
        return apiError(e)
    }
}

export {
    listMailMessage,
    createMailMessage,
}