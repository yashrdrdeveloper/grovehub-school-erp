import { ALERT_TEMPLATE_CLASSES } from "../../../styles/alertTemplate.classes";
import { TABLET_ALERT_LAYOUT_CLASSES } from "../../../styles/alertTemplate.tablet";
import type { AlertTemplateDeviceConfig } from "./types/alertTemplate.deviceConfig";

export const ALERT_TEMPLATE_TABLET_DEVICE_CONFIG: AlertTemplateDeviceConfig = {
  className: `${ALERT_TEMPLATE_CLASSES} ${TABLET_ALERT_LAYOUT_CLASSES}`,
};
