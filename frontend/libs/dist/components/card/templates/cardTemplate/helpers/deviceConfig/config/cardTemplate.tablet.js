import { CARD_DENSITY } from "../../../../../constants/card.density";
export const CARD_TEMPLATE_TABLET_DEVICE_CONFIG = {
    densityClassNames: {
        [CARD_DENSITY.COMPACT]: "[--card-spacing:--spacing(4)]",
        [CARD_DENSITY.COMFORTABLE]: "[--card-spacing:--spacing(5)]",
    },
};
