import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { CARD_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/cardTemplate.desktop";
import { CARD_TEMPLATE_LARGE_DEVICE_CONFIG } from "./config/cardTemplate.large";
import { CARD_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/cardTemplate.mobile";
import { CARD_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/cardTemplate.tablet";
import type { CardTemplateDeviceConfig } from "./config/types/cardTemplate.deviceConfig";
import type { GetCardTemplateDeviceConfig } from "./types/cardTemplate.deviceConfig";

const CARD_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, CardTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: CARD_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: CARD_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: CARD_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: CARD_TEMPLATE_LARGE_DEVICE_CONFIG,
};

export const getCardTemplateDeviceConfig: GetCardTemplateDeviceConfig = (breakpoint) => {
  return CARD_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
