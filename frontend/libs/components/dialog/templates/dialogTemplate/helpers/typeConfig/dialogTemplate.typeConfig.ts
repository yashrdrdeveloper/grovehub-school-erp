import _get from "lodash/get";
import { DIALOG_TYPE } from "../../../../constants/dialog.type";
import type { DialogType } from "../../../../constants/types/dialog.type";
import { getDialogTemplateDrawerConfig } from "./config/dialogTemplate.drawer";
import { getDialogTemplateModalConfig } from "./config/dialogTemplate.modal";
import type { GetDialogTemplateTypeConfig } from "./config/types/dialogTemplate.typeConfig";
import type { GetDialogTemplateTypeConfigByType } from "./types/dialogTemplate.typeConfig";

const DIALOG_TEMPLATE_TYPE_CONFIG_GETTERS: Record<DialogType, GetDialogTemplateTypeConfig> = {
  [DIALOG_TYPE.MODAL]: getDialogTemplateModalConfig,
  [DIALOG_TYPE.DRAWER]: getDialogTemplateDrawerConfig,
};

export const getDialogTemplateTypeConfig: GetDialogTemplateTypeConfigByType = (type, deviceConfig, side) => {
  const getTypeConfig = _get(DIALOG_TEMPLATE_TYPE_CONFIG_GETTERS, type, getDialogTemplateModalConfig);

  return getTypeConfig(deviceConfig, side);
};
