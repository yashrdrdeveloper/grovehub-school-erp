import type { SEPARATOR_ORIENTATION } from "../separator.orientation";

export type SeparatorOrientation =
  (typeof SEPARATOR_ORIENTATION)[keyof typeof SEPARATOR_ORIENTATION];
