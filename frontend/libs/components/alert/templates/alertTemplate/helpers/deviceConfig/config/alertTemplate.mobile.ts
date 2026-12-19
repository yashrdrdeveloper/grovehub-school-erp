import { ALERT_TEMPLATE_CLASSES } from "../../../styles/alertTemplate.classes";
import { MOBILE_ALERT_LAYOUT_CLASSES } from "../../../styles/alertTemplate.mobile";
import type { AlertTemplateDeviceConfig } from "./types/alertTemplate.deviceConfig";

export const ALERT_TEMPLATE_MOBILE_DEVICE_CONFIG: AlertTemplateDeviceConfig = {
  className: `${ALERT_TEMPLATE_CLASSES} ${MOBILE_ALERT_LAYOUT_CLASSES}`,
};
