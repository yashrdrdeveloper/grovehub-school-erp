import type { CARD_DENSITY } from "../card.density";

export type CardDensity = (typeof CARD_DENSITY)[keyof typeof CARD_DENSITY];
