import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

export async function getAutoLoginList() {
    try {
        return apiBack(await axios.get('/api/autologin'))
    } catch (e) {
        return apiError(e)
    }
}
export async function getAutoLoginLink(id) {
    try {
        return apiBack(await axios.get(`/api/autologin/${id}`))
    } catch (e) {
        return apiError(e)
    }
}