import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function listPveNode() {
    try {
        return apiBack(await axios.get('/api/pve/node'))
    } catch (e) {
        return apiError(e)
    }
}
export {
    listPveNode
}