import type { TEXT_TONE } from "../text.tone";

export type TextTone = (typeof TEXT_TONE)[keyof typeof TEXT_TONE];
