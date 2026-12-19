import { CARD_DENSITY } from "../../../../../constants/card.density";
import type { CardTemplateDeviceConfig } from "./types/cardTemplate.deviceConfig";

export const CARD_TEMPLATE_DESKTOP_DEVICE_CONFIG: CardTemplateDeviceConfig = {
  densityClassNames: {
    [CARD_DENSITY.COMPACT]: "[--card-spacing:--spacing(5)]",
    [CARD_DENSITY.COMFORTABLE]: "[--card-spacing:--spacing(6)]",
  },
};
