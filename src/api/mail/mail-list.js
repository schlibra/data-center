import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function listMailList(domain) {
    try {
        return apiBack(await axios.get(`/api/mail/list/${domain}`))
    } catch (e) {
        return apiError(e)
    }
}
async function getMailList(domain, id) {
    try {
        return apiBack(await axios.get(`/api/mail/list/${domain}/${id}`))
    } catch (e) {
        return apiError(e)
    }
}
async function createMailList(domain, email, username, password) {
    try {
        return apiBack(await axios.post(`/api/mail/list/${domain}`, {
            email, username, password
        }))
    } catch (e) {
        return apiError(e)
    }
}
async function updateMailList(domain, recordId, email, username, password) {
    try {
        return apiBack(await axios.put(`/api/mail/list/${domain}/${recordId}`, {
            email, username, password
        }))
    } catch (e) {
        return apiError(e)
    }
}
async function deleteMailList(domain, id) {
    try {
        return apiBack(await axios.delete(`/api/mail/list/${domain}/${id}`))
    } catch (e) {
        return apiError(e)
    }
}
export {
    listMailList,
    getMailList,
    createMailList,
    updateMailList,
    deleteMailList
}