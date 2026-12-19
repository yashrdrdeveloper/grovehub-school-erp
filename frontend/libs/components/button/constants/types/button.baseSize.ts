import type { BUTTON_BASE_SIZE } from "../button.baseSize";

export type ButtonBaseSize =
  (typeof BUTTON_BASE_SIZE)[keyof typeof BUTTON_BASE_SIZE];
