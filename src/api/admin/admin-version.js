import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function getAdminVersion() {
    try {
        return apiBack(await axios.get('/api/admin/version'))
    } catch (e) {
        return apiError(e)
    }
}
async function upgradeAdminVersion() {
    try {
        return apiBack(await axios.post('/api/admin/version', {}))
    } catch (e) {
        return apiError(e)
    }
}
export {
    getAdminVersion,
    upgradeAdminVersion,
}