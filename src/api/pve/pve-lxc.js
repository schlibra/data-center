import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function listPveLxc(node) {
    try {
        return apiBack(await axios.get(`/api/pve/lxc/${node}`))
    } catch (e) {
        return apiError(e)
    }
}
export {
    listPveLxc
}