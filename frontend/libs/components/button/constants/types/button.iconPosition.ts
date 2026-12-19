import type { BUTTON_ICON_POSITION } from "../button.iconPosition";

export type ButtonIconPosition =
  (typeof BUTTON_ICON_POSITION)[keyof typeof BUTTON_ICON_POSITION];
