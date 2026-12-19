import type { TEXT_SIZE } from "../text.size";

export type TextSize = (typeof TEXT_SIZE)[keyof typeof TEXT_SIZE];
