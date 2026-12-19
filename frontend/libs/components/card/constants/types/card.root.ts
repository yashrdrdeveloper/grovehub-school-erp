import type { CARD_ROOT_SIZE } from "../card.root";

export type CardRootSize = (typeof CARD_ROOT_SIZE)[keyof typeof CARD_ROOT_SIZE];
