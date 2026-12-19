import { CARD_DENSITY } from "../constants/card.density";
export const CARD_DENSITY_CLASSES = {
    [CARD_DENSITY.COMPACT]: "[--card-spacing:--spacing(3)] md:[--card-spacing:--spacing(4)] lg:[--card-spacing:--spacing(5)] 2xl:[--card-spacing:--spacing(6)]",
    [CARD_DENSITY.COMFORTABLE]: "[--card-spacing:--spacing(4)] md:[--card-spacing:--spacing(5)] lg:[--card-spacing:--spacing(6)] 2xl:[--card-spacing:--spacing(8)]",
};
