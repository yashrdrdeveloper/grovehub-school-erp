import _get from "lodash/get";
import { DIALOG_TYPE } from "../../../../constants/dialog.type";
import { getDialogTemplateDrawerConfig } from "./config/dialogTemplate.drawer";
import { getDialogTemplateModalConfig } from "./config/dialogTemplate.modal";
const DIALOG_TEMPLATE_TYPE_CONFIG_GETTERS = {
    [DIALOG_TYPE.MODAL]: getDialogTemplateModalConfig,
    [DIALOG_TYPE.DRAWER]: getDialogTemplateDrawerConfig,
};
export const getDialogTemplateTypeConfig = (type, deviceConfig, side) => {
    const getTypeConfig = _get(DIALOG_TEMPLATE_TYPE_CONFIG_GETTERS, type, getDialogTemplateModalConfig);
    return getTypeConfig(deviceConfig, side);
};
