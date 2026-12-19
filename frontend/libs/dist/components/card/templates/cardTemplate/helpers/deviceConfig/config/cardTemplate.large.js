import { CARD_DENSITY } from "../../../../../constants/card.density";
export const CARD_TEMPLATE_LARGE_DEVICE_CONFIG = {
    densityClassNames: {
        [CARD_DENSITY.COMPACT]: "[--card-spacing:--spacing(6)]",
        [CARD_DENSITY.COMFORTABLE]: "[--card-spacing:--spacing(8)]",
    },
};
