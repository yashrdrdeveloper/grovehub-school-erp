import type { BUTTON_BASE_VARIANT } from "../button.baseVariant";

export type ButtonBaseVariant =
  (typeof BUTTON_BASE_VARIANT)[keyof typeof BUTTON_BASE_VARIANT];
