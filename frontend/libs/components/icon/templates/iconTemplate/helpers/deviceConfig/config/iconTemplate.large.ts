import { ICON_SIZE } from "../../../../../constants/icon.size";
import type { IconTemplateDeviceConfig } from "./types/iconTemplate.deviceConfig";

export const ICON_TEMPLATE_LARGE_DEVICE_CONFIG: IconTemplateDeviceConfig = {
  sizeByIconSize: {
    [ICON_SIZE.SMALL]: 18,
    [ICON_SIZE.MEDIUM]: 22,
    [ICON_SIZE.LARGE]: 26,
  },
};
