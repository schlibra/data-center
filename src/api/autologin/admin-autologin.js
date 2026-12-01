import {useTokenStore} from "@/stores/index.js";
import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

const token = useTokenStore()

export async function getAdminAutoLoginList() {
    try {
        return apiBack(await axios.get('/api/admin/autologin', token.config))
    } catch (e) {
        return apiError(e)
    }
}

export async function getAdminAutoLoginInfo(id) {
    try {
        return apiBack(await axios.get(`/api/admin/autologin/${id}`, token.config))
    } catch (e) {
        return apiError(e)
    }
}

export async function createAdminAutoLogin(url, site, icon, name, username, password) {
    try {
        return apiBack(await axios.post('/api/admin/autologin', {url, site, icon, name, username, password}, token.config))
    } catch (e) {
        return apiError(e)
    }
}

export async function updateAdminAutoLogin(id, url, site, icon, name, username, password) {
    try {
        return apiBack(await axios.put(`/api/admin/autologin/${id}`, {url, site, icon, name, username, password}, token.config))
    } catch (e) {
        return apiError(e)
    }
}

export async function deleteAdminAutoLogin(id) {
    try {
        return apiBack(await axios.delete(`/api/admin/autologin/${id}`, token.config))
    } catch (e) {
        return apiError(e)
    }
}