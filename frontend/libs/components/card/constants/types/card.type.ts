import type { CARD_TYPE } from "../card.type";

export type CardType = (typeof CARD_TYPE)[keyof typeof CARD_TYPE];
