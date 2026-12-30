import {apiBack, apiError} from "@/utils/index.js";
import axios from "axios";

async function listPveQemu(node) {
    try {
        return apiBack(await axios.get(`/api/pve/qemu/${node}`))
    } catch (e) {
        return apiError(e)
    }
}
export {
    listPveQemu
}