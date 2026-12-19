import type { GetDialogTemplateTypeConfig } from "./types/dialogTemplate.typeConfig";

export const getDialogTemplateDrawerConfig: GetDialogTemplateTypeConfig = (deviceConfig, side) => {
  return { className: deviceConfig.drawerClassNames[side] };
};
