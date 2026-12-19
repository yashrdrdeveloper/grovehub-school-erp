import { ICON_SIZE } from "../../../../../constants/icon.size";
import type { IconTemplateDeviceConfig } from "./types/iconTemplate.deviceConfig";

export const ICON_TEMPLATE_DESKTOP_DEVICE_CONFIG: IconTemplateDeviceConfig = {
  sizeByIconSize: {
    [ICON_SIZE.SMALL]: 16,
    [ICON_SIZE.MEDIUM]: 20,
    [ICON_SIZE.LARGE]: 24,
  },
};
