import { getDialogTemplateDeviceConfig } from "./deviceConfig/dialogTemplate.deviceConfig";
import { getDialogTemplateTypeConfig } from "./typeConfig/dialogTemplate.typeConfig";
import type { GetDialogTemplateLayoutConfig } from "./types/dialogTemplate.layoutConfig";

export const getDialogTemplateLayoutConfig: GetDialogTemplateLayoutConfig = (breakpoint, type, side) => {
  const deviceConfig = getDialogTemplateDeviceConfig(breakpoint);
  const typeConfig = getDialogTemplateTypeConfig(type, deviceConfig, side);

  return typeConfig;
};
