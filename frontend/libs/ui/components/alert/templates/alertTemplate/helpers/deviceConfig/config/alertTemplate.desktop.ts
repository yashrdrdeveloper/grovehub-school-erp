import { ALERT_TEMPLATE_CLASSES } from "../../../styles/alertTemplate.classes";
import { DESKTOP_ALERT_LAYOUT_CLASSES } from "../../../styles/alertTemplate.desktop";
import type { AlertTemplateDeviceConfig } from "./types/alertTemplate.deviceConfig";

export const ALERT_TEMPLATE_DESKTOP_DEVICE_CONFIG: AlertTemplateDeviceConfig = {
  className: `${ALERT_TEMPLATE_CLASSES} ${DESKTOP_ALERT_LAYOUT_CLASSES}`,
};
