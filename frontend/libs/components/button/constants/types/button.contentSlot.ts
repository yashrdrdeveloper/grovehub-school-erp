import type { BUTTON_CONTENT_SLOT } from "../button.contentSlot";

export type ButtonContentSlot =
  (typeof BUTTON_CONTENT_SLOT)[keyof typeof BUTTON_CONTENT_SLOT];
