import type { GetDialogTemplateTypeConfig } from "./types/dialogTemplate.typeConfig";

export const getDialogTemplateModalConfig: GetDialogTemplateTypeConfig = (deviceConfig) => {
  return { className: deviceConfig.modalClassName };
};
