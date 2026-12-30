import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function listAdminSettings() {
    try {
        return apiBack(await axios.get('/api/admin/settings'))
    } catch (e) {
        return apiError(e)
    }
}
async function getAdminSettings(id) {
    try {
        return apiBack(await axios.get(`/api/admin/settings/${id}`))
    } catch (e) {
        return apiError(e)
    }
}
async function setAdminSettings(key, name, value) {
    try {
        return apiBack(await axios.put('/api/admin/settings', {key, name, value}))
    } catch (e) {
        return apiError(e)
    }
}
async function createAdminSettings(key, name, value) {
    try {
        return apiBack(await axios.post('/api/admin/settings', {key, name, value}))
    } catch (e) {
        return apiError(e)
    }
}
async function updateAdminSettings(id, name, value) {
    try {
        return apiBack(await axios.put(`/api/admin/settings/${id}`, {name, value}))
    } catch (e) {
        return apiError(e)
    }
}
async function deleteAdminSettings(id) {
    try {
        return apiBack(await axios.delete(`/api/admin/settings/${id}`))
    } catch (e) {
        return apiError(e)
    }
}
export {
    listAdminSettings,
    getAdminSettings,
    setAdminSettings,
    createAdminSettings,
    updateAdminSettings,
    deleteAdminSettings,
}