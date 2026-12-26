import {apiBack, apiError} from "@/utils";
import {useTokenStore} from "@/stores";
import axios from "axios";

const token = useTokenStore()

export async function getConfig(key) {
    try {
        return apiBack(await axios.get(`/api/config/${key}`, token.config))
    } catch (e) {
        return apiError(e)
    }
}